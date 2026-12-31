package observatory

import java.io.File
import java.nio.file.{Files, Paths}
import java.time.{DateTimeException, LocalDate}

import org.apache.spark.rdd.RDD
import org.apache.spark.sql._
import org.apache.spark.sql.functions._
import org.apache.spark.sql.types._

/**
  * 1st milestone: data extraction
  */
object Extraction {

  lazy val spark: SparkSession = {
    val session =
      SparkSession
        .builder()
        .appName("Observatory")
        .master("local[*]")
        .config("spark.ui.enabled", "false")
        .config("spark.driver.host", "127.0.0.1")
        .config("spark.driver.bindAddress", "127.0.0.1")
        .config("spark.sql.shuffle.partitions", "16")
        .config("spark.sql.ansi.enabled", "false")
        .getOrCreate()
    session.sparkContext.setLogLevel("WARN")
    session
  }

  import spark.implicits._

  private val stationSchema = StructType(Seq(
    StructField("stn", StringType, nullable = true),
    StructField("wban", StringType, nullable = true),
    StructField("lat", DoubleType, nullable = true),
    StructField("lon", DoubleType, nullable = true)
  ))

  private val temperatureSchema = StructType(Seq(
    StructField("stn", StringType, nullable = true),
    StructField("wban", StringType, nullable = true),
    StructField("month", IntegerType, nullable = true),
    StructField("day", IntegerType, nullable = true),
    StructField("tempF", DoubleType, nullable = true)
  ))

  /**
    * @param year             Year number
    * @param stationsFile     Path of the stations resource file to use (e.g. "/stations.csv")
    * @param temperaturesFile Path of the temperatures resource file to use (e.g. "/1975.csv")
    * @return A sequence containing triplets (date, location, temperature)
    */
  def locateTemperatures(year: Year,
                         stationsFile: String,
                         temperaturesFile: String): Iterable[(LocalDate, Location, Temperature)] =
    sparkLocateTemperatures(year, stationsFile, temperaturesFile).collect()

  def sparkLocateTemperatures(year: Year,
                              stationsFile: String,
                              temperaturesFile: String): RDD[(LocalDate, Location, Temperature)] = {
    joined(stationsFile, temperaturesFile).rdd.flatMap { row =>
      val month = row.getInt(2)
      val day = row.getInt(3)
      try {
        val date = LocalDate.of(year, month, day)
        Some((date, Location(row.getDouble(0), row.getDouble(1)), row.getDouble(4)))
      } catch {
        case _: DateTimeException => None
      }
    }
  }

  /**
    * Average Celsius temperature at each station location for one year.
    * Aggregation stays in Spark; only the per-location averages are collected.
    */
  def yearlyAverages(year: Year,
                     stationsFile: String,
                     temperaturesFile: String): Iterable[(Location, Temperature)] = {
    val _ = year
    joined(stationsFile, temperaturesFile)
      .groupBy($"lat", $"lon")
      .agg(avg($"tempC").as("tempC"))
      .collect()
      .map(row => (Location(row.getDouble(0), row.getDouble(1)), row.getDouble(2)))
  }

  def fahrToCel(temp: Double): Double = (temp - 32.0) * 5.0 / 9.0

  /**
    * @param records A sequence containing triplets (date, location, temperature)
    * @return A sequence containing, for each location, the average temperature over the year.
    */
  def locationYearlyAverageRecords(records: Iterable[(LocalDate, Location, Temperature)]): Iterable[(Location, Temperature)] =
    records.groupBy(_._2).map { case (location, samples) =>
      val temperatures = samples.iterator.map(_._3).toArray
      (location, temperatures.sum / temperatures.length)
    }

  private def stationId(stn: Column, wban: Column): Column =
    concat(coalesce(trim(stn), lit("")), lit("|"), coalesce(trim(wban), lit("")))

  private def joined(stationsFile: String, temperaturesFile: String): DataFrame = {
    val stations = spark.read
      .schema(stationSchema)
      .option("mode", "PERMISSIVE")
      .csv(sparkPath(stationsFile))
      .filter($"lat".isNotNull && $"lon".isNotNull)
      .withColumn("id", stationId($"stn", $"wban"))
      .select($"id", $"lat", $"lon")

    val temperatures = spark.read
      .schema(temperatureSchema)
      .option("mode", "PERMISSIVE")
      .csv(sparkPath(temperaturesFile))
      .filter($"tempF".isNotNull && $"tempF" > lit(-100.0) && $"tempF" < lit(150.0) &&
        $"month".isNotNull && $"day".isNotNull)
      .withColumn("id", stationId($"stn", $"wban"))
      .withColumn("tempC", ($"tempF" - lit(32.0)) * lit(5.0) / lit(9.0))
      .select($"id", $"month", $"day", $"tempC")

    stations.join(temperatures, Seq("id"), "inner")
      .select($"lat", $"lon", $"month", $"day", $"tempC")
  }

  private def sparkPath(resource: String): String = {
    val file = resolveDataFile(resource)
    val absolute = file.getAbsoluteFile
    if (!absolute.getPath.contains(" ")) absolute.getPath
    else {
      val linkDir = Paths.get(System.getProperty("java.io.tmpdir"), "observatory-data")
      Files.createDirectories(linkDir)
      val link = linkDir.resolve(absolute.getName)
      if (!Files.isSymbolicLink(link)) {
        if (Files.exists(link)) Files.delete(link)
        Files.createSymbolicLink(link, absolute.toPath)
      }
      link.toAbsolutePath.toString
    }
  }

  def resolveDataFile(resource: String): File = {
    val name = if (resource.startsWith("/")) resource.drop(1) else resource
    val configured = sys.env.get("OBSERVATORY_DATA").toSeq.map(dir => new File(dir, name))
    val candidates = configured ++ Seq(
      new File(name),
      new File("src/main/resources", name),
      new File("src/test/resources", name),
      new File("observatory/src/main/resources", name),
      new File("../resources", name),
      new File("resources", name),
      new File("data", name)
    )
    candidates.find(file => file.isFile && file.length > 0).getOrElse {
      val url = Option(getClass.getResource("/" + name))
        .getOrElse(throw new IllegalArgumentException(
          s"Could not find $resource. Set OBSERVATORY_DATA to the directory with stations.csv and the yearly files."))
      if (url.getProtocol != "file")
        throw new IllegalArgumentException(s"Resource $resource is not a local file: $url")
      new File(url.toURI)
    }
  }
}
