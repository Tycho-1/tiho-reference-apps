package observatory

import java.awt.image.BufferedImage

/**
  * 3rd milestone: interactive visualization
  */
object Interaction {

  /**
    * @param tile Tile coordinates
    * @return The latitude and longitude of the top-left corner of the tile,
    *         as per http://wiki.openstreetmap.org/wiki/Slippy_map_tilenames
    */
  def tileLocation(tile: Tile): Location = {
    val n = math.pow(2.0, tile.zoom.toDouble)
    val lon = tile.x.toDouble / n * 360.0 - 180.0
    val lat = math.toDegrees(math.atan(math.sinh(math.Pi * (1.0 - 2.0 * tile.y.toDouble / n))))
    Location(lat, lon)
  }

  /**
    * @param temperatures Known temperatures
    * @param colors Color scale
    * @param tile Tile coordinates
    * @return A 256×256 image showing the contents of the given tile
    */
  def tile(temperatures: Iterable[(Location, Temperature)],
           colors: Iterable[(Temperature, Color)],
           tile: Tile): BufferedImage = {
    val index = StationIndex(temperatures)
    val sorted = colors.toArray.sortBy(_._1)
    val pixels = new Array[Int](256 * 256)
    var y = 0
    while (y < 256) {
      var x = 0
      while (x < 256) {
        val location = tileLocation(Tile(tile.x * 256 + x, tile.y * 256 + y, tile.zoom + 8))
        val color = Visualization.interpolateSorted(sorted, index.predict(location.lat, location.lon))
        pixels(y * 256 + x) = Visualization.argb(color.red, color.green, color.blue)
        x += 1
      }
      y += 1
    }
    Visualization.raster(256, 256, pixels)
  }

  /**
    * Generates all the tiles for zoom levels 0 to 3 (included), for all the given years.
    * @param yearlyData Sequence of (year, data), where `data` is some data associated with
    *                   `year`. The type of `data` can be anything.
    * @param generateImage Function that generates an image given a year, a zoom level, the x and
    *                      y coordinates of the tile and the data to build the image from
    */
  def generateTiles[Data](yearlyData: Iterable[(Year, Data)],
                          generateImage: (Year, Tile, Data) => Unit): Unit = {
    for ((year, data) <- yearlyData) {
      var zoom = 0
      while (zoom <= 3) {
        val n = 1 << zoom
        var x = 0
        while (x < n) {
          var y = 0
          while (y < n) {
            generateImage(year, Tile(x, y, zoom), data)
            y += 1
          }
          x += 1
        }
        zoom += 1
      }
    }
  }
}
