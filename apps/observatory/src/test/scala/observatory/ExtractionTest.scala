package observatory

import org.scalatest.funsuite.AnyFunSuite

trait ExtractionTest extends AnyFunSuite {


  test("Antipodes returns true for antipodes locations") {
    val loc1 = new Location(48.6, 7.8)
    val loc2 = new Location(-48.6, 7.8 - 180)
    assert(Visualization.antipodes(loc1, loc2) === true, f"$loc1 must be antipode of $loc2")
    assert(Visualization.antipodes(loc2, loc1) === true, f"$loc2 must be antipode of $loc1")
    assert(Visualization.antipodes(loc1, new Location(-48.6, 7.8)) === false)
  }


  test("Distance increases with different latitudes") {
    var loc1 = new Location( 0, 7.8)
    var loc2 = new Location( 20, 7.8)
    var loc3 = new Location( 40, 7.8)
    assert(Visualization.distance(loc1, loc2) < Visualization.distance(loc1, loc3))
  }

  test("Distance revolves around the world") {

    // same hemisphere
    var locNorth1 = new Location( 80, 60)
    var locNorth2 = new Location( 88, -170)
    var locInNorth = new Location( 87, 60)
    assert(Visualization.distance(locNorth1, locInNorth) > Visualization.distance(locNorth2, locInNorth) )

      // longitude loops at 180

    // same hemisphere
    var locEast = new Location( 2, -179)
    var locWest = new Location( 2, 175)
    var locinWest = new Location( 2, 178)
    assert(math.abs(Visualization.distance(locWest, locinWest) - Visualization.distance(locEast, locinWest)) < 1e-6)
  }


  test("temperatures interpolation from official test ") {

    // same hemisphere
    var col1 = Color(255,0,0)
    var col2 = Color(0,0,255)
    var temp1:Temperature = -100
    var temp2:Temperature = 36.3985071983254
    val points = Iterable((temp1,col1),(temp2,col2))
    assert(Visualization.interpolateColor(points,-100)== Color(255,0,0))
       }

  test("temperatures interpolation my setting") {

    // same hemisphere
    var col1 = new Color(100, 100,100)
    var col2 = new Color( 200, 200,200)
    var temp1:Temperature = 10
    var temp2:Temperature = 20
    val points = Iterable((temp1,col1),(temp2,col2))
    assert(Visualization.interpolateColor(points,15)== Color(150,150,150))
  }




  test("visualize grader 2") {

    val locations = List(
      (Location(45.0, -90.0), 20.0),
      (Location(45.0, 90.0), 0.0),
      (Location(0.0, 0.0), 10.0),
      (Location(-45.0, -90.0), 0.0),
      (Location(-45.0, 90.0), 20.0))
    val colorMap = List(
      (0.0, Color(255, 0, 0)),
      (10.0, Color(0, 255, 0)),
      (20.0 , Color(0  , 0  , 255))
    )
    val pt: Location = Location(-27.059125784374057,-178.59375)
    val temperature = Visualization.predictTemperature(locations, pt)

    val color = Visualization.interpolateColor(colorMap, temperature)
    println((color, temperature))

    assert(color.red>color.blue, "interpolateColor")
  }


  test("predictTemperature returns a known temperature within 1 km") {
    val samples = List((Location(45.0, 10.0), 12.5), (Location(-20.0, 40.0), -3.0))
    assert(math.abs(Visualization.predictTemperature(samples, Location(45.0, 10.0)) - 12.5) < 1e-6)
  }

  test("predictTemperature averages equidistant stations") {
    val samples = List((Location(0.0, 0.0), 10.0), (Location(0.0, 2.0), 20.0))
    val predicted = Visualization.predictTemperature(samples, Location(0.0, 1.0))
    assert(math.abs(predicted - 15.0) < 1e-6)
  }

  test("Spark reads a year of station temperatures") {
    val averages = Extraction.yearlyAverages(1975, "/stations.csv", "/1975.csv")
    assert(averages.nonEmpty)
    val byLocation = averages.toMap
    assert(math.abs(byLocation(Location(45.0, 10.0)) - 10.0) < 1e-6)
    assert(math.abs(byLocation(Location(0.0, 0.0)) - 0.0) < 1e-6)
  }

  test("fahrenheit to celsius") {
    assert(math.abs(Extraction.fahrToCel(32.0)) < 1e-9)
    assert(math.abs(Extraction.fahrToCel(212.0) - 100.0) < 1e-9)
  }


}