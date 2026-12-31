package observatory

import org.scalatest.funsuite.AnyFunSuite

trait InteractionTest extends AnyFunSuite {

  test("origin tile sits at the north-west corner of the web map") {
    val location = Interaction.tileLocation(Tile(0, 0, 0))
    assert(math.abs(location.lon + 180.0) < 1e-9)
    assert(math.abs(location.lat - 85.0511287798066) < 1e-9)
  }

  test("bilinear interpolation of a unit square") {
    val value = Visualization2.bilinearInterpolation(CellPoint(0.5, 0.5), 0.0, 0.0, 10.0, 10.0)
    assert(math.abs(value - 5.0) < 1e-9)
  }

}
