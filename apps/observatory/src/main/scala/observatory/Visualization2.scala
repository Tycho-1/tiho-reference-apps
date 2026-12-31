package observatory

import java.awt.image.BufferedImage

/**
  * 5th milestone: value-added information visualization
  */
object Visualization2 {

  /**
    * @param point (x, y) coordinates of a point in the grid cell
    * @param d00 Top-left value
    * @param d01 Bottom-left value
    * @param d10 Top-right value
    * @param d11 Bottom-right value
    * @return A guess of the value at (x, y) based on the four known values, using bilinear interpolation
    *         See https://en.wikipedia.org/wiki/Bilinear_interpolation#Unit_Square
    */
  def bilinearInterpolation(point: CellPoint,
                            d00: Temperature,
                            d01: Temperature,
                            d10: Temperature,
                            d11: Temperature): Temperature = {
    val x = point.x
    val y = point.y
    d00 * (1 - x) * (1 - y) +
      d10 * x * (1 - y) +
      d01 * (1 - x) * y +
      d11 * x * y
  }

  /**
    * @param grid Grid to visualize
    * @param colors Color scale to use
    * @param tile Tile coordinates to visualize
    * @return The image of the tile at (x, y, zoom) showing the grid using the given color scale
    */
  def visualizeGrid(grid: GridLocation => Temperature,
                    colors: Iterable[(Temperature, Color)],
                    tile: Tile): BufferedImage = {
    val sorted = colors.toArray.sortBy(_._1)
    val pixels = new Array[Int](256 * 256)
    var y = 0
    while (y < 256) {
      var x = 0
      while (x < 256) {
        val location = Interaction.tileLocation(Tile(tile.x * 256 + x, tile.y * 256 + y, tile.zoom + 8))
        val color = Visualization.interpolateSorted(sorted, sample(grid, location))
        pixels(y * 256 + x) = Visualization.argb(color.red, color.green, color.blue)
        x += 1
      }
      y += 1
    }
    Visualization.raster(256, 256, pixels)
  }

  def sample(grid: GridLocation => Temperature, location: Location): Temperature = {
    if (location.lat >= GeoGrid.MaxLat) grid(GridLocation(GeoGrid.MaxLat, roundLon(location.lon)))
    else if (location.lat <= GeoGrid.MinLat) grid(GridLocation(GeoGrid.MinLat, roundLon(location.lon)))
    else {
      val lat = math.min(location.lat, GeoGrid.MaxLat - 1e-9)
      val lon = wrapLon(location.lon)
      val lat0 = math.floor(lat).toInt
      val lat1 = lat0 + 1
      val lon0 = math.floor(lon).toInt
      val lon1 = GeoGrid.normalizeLon(lon0 + 1)
      val x = lon - lon0
      val y = lat1 - lat
      bilinearInterpolation(
        CellPoint(x, y),
        grid(GridLocation(lat1, lon0)),
        grid(GridLocation(lat0, lon0)),
        grid(GridLocation(lat1, lon1)),
        grid(GridLocation(lat0, lon1))
      )
    }
  }

  private def wrapLon(lon: Double): Double = {
    var value = lon
    while (value < -180.0) value += 360.0
    while (value >= 180.0) value -= 360.0
    value
  }

  private def roundLon(lon: Double): Int =
    GeoGrid.normalizeLon(math.round(wrapLon(lon)).toInt)
}
