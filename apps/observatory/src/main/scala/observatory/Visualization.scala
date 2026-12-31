package observatory

import java.awt.image.BufferedImage
import java.io.File
import java.util.concurrent.atomic.AtomicInteger
import java.util.stream.IntStream

import javax.imageio.ImageIO

/**
  * 2nd milestone: basic visualization
  */
object Visualization {

  val EarthRadiusKm = 6371.0
  val Power = 2.0
  val CloseKm = 1.0
  val CloseHaversine: Double =
    math.pow(math.sin(CloseKm / (2.0 * EarthRadiusKm)), 2)

  def distance(point1: Location, point2: Location): Double = {
    val central = centralAngle(point1.lat, point1.lon, point2.lat, point2.lon)
    EarthRadiusKm * central
  }

  def antipodes(point1: Location, point2: Location): Boolean = {
    val lonDelta = math.abs(point1.lon - point2.lon) % 360.0
    val shortest = math.min(lonDelta, 360.0 - lonDelta)
    math.abs(point1.lat + point2.lat) < 1e-6 && math.abs(shortest - 180.0) < 1e-6
  }

  /**
    * @param temperatures Known temperatures: pairs containing a location and the temperature at this location
    * @param location     Location where to predict the temperature
    * @return The predicted temperature at `location`
    */
  def predictTemperature(temperatures: Iterable[(Location, Temperature)],
                         location: Location): Temperature =
    StationIndex(temperatures).predict(location.lat, location.lon)

  /**
    * @param points Pairs containing a value and its associated color
    * @param value  The value to interpolate
    * @return The color that corresponds to `value`, according to the color scale defined by `points`
    */
  def interpolateColor(points: Iterable[(Temperature, Color)], value: Temperature): Color =
    interpolateSorted(points.toArray.sortBy(_._1), value)

  def interpolateSorted(sorted: Array[(Temperature, Color)], value: Temperature): Color = {
    if (sorted.isEmpty) Color(0, 0, 0)
    else if (value <= sorted(0)._1) sorted(0)._2
    else if (value >= sorted(sorted.length - 1)._1) sorted(sorted.length - 1)._2
    else {
      var i = 1
      while (i < sorted.length && sorted(i)._1 < value) i += 1
      val (lowerT, lowerC) = sorted(i - 1)
      val (upperT, upperC) = sorted(i)
      val span = upperT - lowerT
      if (span == 0.0) lowerC
      else {
        val ratio = (value - lowerT) / span
        Color(
          lerp(lowerC.red, upperC.red, ratio),
          lerp(lowerC.green, upperC.green, ratio),
          lerp(lowerC.blue, upperC.blue, ratio)
        )
      }
    }
  }

  /**
    * @param temperatures Known temperatures
    * @param colors       Color scale
    * @return A 360×180 image where each pixel shows the predicted temperature at its location
    */
  def visualize(temperatures: Iterable[(Location, Temperature)],
                colors: Iterable[(Temperature, Color)]): BufferedImage = {
    val grid = buildGrid(temperatures)
    val sorted = colors.toArray.sortBy(_._1)
    val pixels = new Array[Int](360 * 180)
    var y = 0
    while (y < 180) {
      val lat = 90 - y
      var x = 0
      while (x < 360) {
        val lon = x - 180
        val color = interpolateSorted(sorted, grid(GeoGrid.index(lat, lon)))
        pixels(y * 360 + x) = argb(color.red, color.green, color.blue)
        x += 1
      }
      y += 1
    }
    raster(360, 180, pixels)
  }

  def buildGrid(temperatures: Iterable[(Location, Temperature)]): Array[Double] = {
    val index = StationIndex(temperatures)
    val grid = new Array[Double](GeoGrid.Size)
    if (index.size == 0) return grid
    val done = new AtomicInteger()
    IntStream.range(0, GeoGrid.Height).parallel().forEach { latIdx =>
      val lat = (GeoGrid.MinLat + latIdx).toDouble
      val row = latIdx * GeoGrid.Width
      var lonIdx = 0
      while (lonIdx < GeoGrid.Width) {
        val lon = (GeoGrid.MinLon + lonIdx).toDouble
        grid(row + lonIdx) = index.predict(lat, lon)
        lonIdx += 1
      }
      val finished = done.incrementAndGet()
      if (finished % 45 == 0 || finished == GeoGrid.Height)
        println(s"    interpolated $finished/${GeoGrid.Height} latitude bands (${index.size} stations)")
    }
    grid
  }

  def argb(red: Int, green: Int, blue: Int, alpha: Int = 255): Int =
    (alpha << 24) | ((red & 0xff) << 16) | ((green & 0xff) << 8) | (blue & 0xff)

  def raster(width: Int, height: Int, pixels: Array[Int]): BufferedImage = {
    val image = new BufferedImage(width, height, BufferedImage.TYPE_INT_ARGB)
    image.setRGB(0, 0, width, height, pixels, 0, width)
    image
  }

  def writePng(image: BufferedImage, file: File): Unit = {
    val parent = file.getParentFile
    if (parent != null) parent.mkdirs()
    if (!ImageIO.write(image, "png", file))
      throw new IllegalStateException("No PNG writer is available")
  }

  private def lerp(from: Int, to: Int, ratio: Double): Int =
    math.round(from + (to - from) * ratio).toInt

  private def centralAngle(lat1Deg: Double, lon1Deg: Double, lat2Deg: Double, lon2Deg: Double): Double = {
    val lat1 = math.toRadians(lat1Deg)
    val lat2 = math.toRadians(lat2Deg)
    val dLat = lat2 - lat1
    val dLon = math.toRadians(lon2Deg - lon1Deg)
    val h = math.sin(dLat / 2) * math.sin(dLat / 2) +
      math.cos(lat1) * math.cos(lat2) * math.sin(dLon / 2) * math.sin(dLon / 2)
    2.0 * math.asin(math.min(1.0, math.sqrt(math.max(0.0, h))))
  }
}

/**
  * Inverse-distance weighting over a fixed set of stations.
  * Station trigonometry is computed once and reused for every grid point.
  */
final class StationIndex private (latRad: Array[Double],
                                  lonRad: Array[Double],
                                  cosLat: Array[Double],
                                  temps: Array[Double]) {
  val size: Int = temps.length

  def predict(latDeg: Double, lonDeg: Double): Temperature = {
    val n = temps.length
    if (n == 0) return 0.0
    val lat = math.toRadians(latDeg)
    val lon = math.toRadians(lonDeg)
    val queryCos = math.cos(lat)
    var i = 0
    var numerator = 0.0
    var denominator = 0.0
    while (i < n) {
      val dLat = lat - latRad(i)
      val dLon = lon - lonRad(i)
      val sinDLat = math.sin(dLat * 0.5)
      val sinDLon = math.sin(dLon * 0.5)
      val h = sinDLat * sinDLat + queryCos * cosLat(i) * sinDLon * sinDLon
      if (h < Visualization.CloseHaversine) {
        val km = 2.0 * Visualization.EarthRadiusKm * math.asin(math.min(1.0, math.sqrt(math.max(0.0, h))))
        if (km < Visualization.CloseKm) return temps(i)
      }
      val angle = 2.0 * math.asin(math.min(1.0, math.sqrt(math.max(0.0, h))))
      val km = Visualization.EarthRadiusKm * angle
      val weight = 1.0 / math.pow(km, Visualization.Power)
      numerator += weight * temps(i)
      denominator += weight
      i += 1
    }
    if (denominator == 0.0) 0.0 else numerator / denominator
  }
}

object StationIndex {
  def apply(temperatures: Iterable[(Location, Temperature)]): StationIndex = {
    val samples = temperatures.iterator.filter(sample => !java.lang.Double.isNaN(sample._2)).toArray
    val n = samples.length
    val latRad = new Array[Double](n)
    val lonRad = new Array[Double](n)
    val cosLat = new Array[Double](n)
    val temps = new Array[Double](n)
    var i = 0
    while (i < n) {
      val (location, temperature) = samples(i)
      val lat = math.toRadians(location.lat)
      latRad(i) = lat
      lonRad(i) = math.toRadians(location.lon)
      cosLat(i) = math.cos(lat)
      temps(i) = temperature
      i += 1
    }
    new StationIndex(latRad, lonRad, cosLat, temps)
  }
}
