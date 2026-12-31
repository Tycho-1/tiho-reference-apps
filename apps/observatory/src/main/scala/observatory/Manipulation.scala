package observatory

/**
  * 4th milestone: value-added information
  */
object Manipulation {

  /**
    * @param temperatures Known temperatures
    * @return A function that, given a latitude in [-89, 90] and a longitude in [-180, 179],
    *         returns the predicted temperature at this location
    */
  def makeGrid(temperatures: Iterable[(Location, Temperature)]): GridLocation => Temperature =
    asFunction(Visualization.buildGrid(temperatures))

  def asFunction(values: Array[Double]): GridLocation => Temperature = { location =>
    values(GeoGrid.index(GeoGrid.clampLat(location.lat), location.lon))
  }

  def averageGrids(grids: Iterable[Array[Double]]): Array[Double] = {
    val arrays = grids.toArray
    val out = new Array[Double](GeoGrid.Size)
    if (arrays.isEmpty) return out
    val count = arrays.length
    var i = 0
    while (i < out.length) {
      var sum = 0.0
      var k = 0
      while (k < count) {
        sum += arrays(k)(i)
        k += 1
      }
      out(i) = sum / count
      i += 1
    }
    out
  }

  def deviationGrid(values: Array[Double], normals: Array[Double]): Array[Double] = {
    val out = new Array[Double](values.length)
    var i = 0
    while (i < out.length) {
      out(i) = values(i) - normals(i)
      i += 1
    }
    out
  }

  /**
    * @param temperaturess Sequence of known temperatures over the years (each element of the collection
    *                      is a collection of pairs of location and temperature)
    * @return A function that, given a latitude and a longitude, returns the average temperature at this location
    */
  def average(temperaturess: Iterable[Iterable[(Location, Temperature)]]): GridLocation => Temperature =
    asFunction(averageGrids(temperaturess.map(Visualization.buildGrid)))

  /**
    * @param temperatures Known temperatures
    * @param normals A grid containing the “normal” temperatures
    * @return A grid containing the deviations compared to the normal temperatures
    */
  def deviation(temperatures: Iterable[(Location, Temperature)],
                normals: GridLocation => Temperature): GridLocation => Temperature = {
    val grid = makeGrid(temperatures)
    location => grid(location) - normals(location)
  }
}
