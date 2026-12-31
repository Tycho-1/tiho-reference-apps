package observatory

import java.io._
import java.net.{HttpURLConnection, InetSocketAddress, URI, URLDecoder}
import java.nio.file.Files

import com.sun.net.httpserver.{HttpExchange, HttpServer}

/**
  * Builds map tiles from the station and yearly temperature files, then serves the observatory.
  *
  * Tiles already on disk are kept, so stopping and starting again continues where it left off.
  * Pass year numbers to generate only those years, for example: runMain observatory.Main 2015
  *
  * `-healthcheck` asks the local server for /healthz and exits. The image has no curl.
  */
object Main {

  @volatile private var status = "Starting the observatory"
  @volatile private var server: HttpServer = _

  def main(args: Array[String]): Unit = {
    if (args.contains("-healthcheck")) {
      sys.exit(checkHealth())
    }
    run(args.filterNot(_ == "-healthcheck"))
  }

  private def checkHealth(): Int = {
    val port = sys.env.get("OBSERVATORY_PORT").flatMap(value => scala.util.Try(value.toInt).toOption).getOrElse(8080)
    try {
      val connection = URI.create(s"http://127.0.0.1:$port/healthz").toURL.openConnection().asInstanceOf[HttpURLConnection]
      connection.setConnectTimeout(2000)
      connection.setReadTimeout(2000)
      val code = connection.getResponseCode
      connection.disconnect()
      if (code == 200) 0 else 1
    } catch {
      case _: Exception => 1
    }
  }

  private def run(args: Array[String]): Unit = {
    val allYears = Interaction2.temperatureYears
    val selectedYears: Seq[Year] =
      if (args.isEmpty) allYears
      else args.iterator.map(_.toInt).toSeq.distinct.sorted

    val root = workDir
    val bindHost = sys.env.getOrElse("OBSERVATORY_HOST", "127.0.0.1")
    val requestedPort =
      sys.env.get("OBSERVATORY_PORT").flatMap(value => scala.util.Try(value.toInt).toOption)

    val bound = bind(bindHost, requestedPort)
    server = bound._1
    val port = bound._2
    server.setExecutor(java.util.concurrent.Executors.newFixedThreadPool(4))
    server.start()
    val browseHost = if (bindHost == "0.0.0.0" || bindHost == "::") "127.0.0.1" else bindHost
    println(s"Observatory: http://$browseHost:$port/interaction2.html")
    println("Leave this process running while you look at the map. Press Ctrl+C to stop.")

    Runtime.getRuntime.addShutdownHook(new Thread(() => {
      if (server != null) server.stop(1)
    }))

    try {
      generate(root, selectedYears, port)
      status = "Ready. Every requested map tile has been generated."
      println(status)
    } catch {
      case e: Throwable =>
        status = "Generation failed: " + e.getMessage
        println(status)
        e.printStackTrace(System.out)
    }

    Thread.currentThread.join()
  }

  private def workDir: File = {
    val configured = sys.env.get("OBSERVATORY_WORK").map(new File(_))
    configured.getOrElse(new File(".")).getCanonicalFile
  }

  private def generate(root: File, selectedYears: Seq[Year], port: Int): Unit = {
    val stations = Extraction.resolveDataFile("/stations.csv")
    println(s"Stations file: ${stations.getAbsolutePath}")
    selectedYears.foreach { year =>
      val temperatures = Extraction.resolveDataFile(s"/$year.csv")
      println(s"Temperature file $year: ${temperatures.getAbsolutePath} (${temperatures.length / (1024 * 1024)} MB)")
    }

    val grids = scala.collection.mutable.Map.empty[Year, Array[Double]]
    selectedYears.foreach { year =>
      val grid = loadOrCompute(root, year)
      grids(year) = grid
      status = s"Writing temperature tiles for $year"
      println(status)
      writeTiles(root, "temperatures", year, grid, Interaction2.temperatureColors)
      if (year == selectedYears.head || year == 2015)
        println(s"Temperature map for $year is ready at http://127.0.0.1:$port/interaction2.html")
    }

    val normalsReady = Interaction2.normalYears.forall(year => gridFile(root, year).isFile)
    val deviationTargets = selectedYears.filter(Interaction2.deviationYears.contains)
    if (normalsReady && deviationTargets.nonEmpty) {
      status = "Averaging the 1975-1989 normals"
      println(status)
      val normalGrids = Interaction2.normalYears.map { year =>
        grids.getOrElse(year, readGrid(gridFile(root, year)))
      }
      val normals = Manipulation.averageGrids(normalGrids)
      deviationTargets.foreach { year =>
        val values = grids.getOrElse(year, readGrid(gridFile(root, year)))
        status = s"Writing deviation tiles for $year"
        println(status)
        writeTiles(root, "deviations", year, Manipulation.deviationGrid(values, normals), Interaction2.deviationColors)
      }
    } else if (deviationTargets.nonEmpty) {
      println("Deviation maps need the 1975-1989 grids. They will be built on a full run.")
    }
  }

  private def loadOrCompute(root: File, year: Year): Array[Double] = {
    val file = gridFile(root, year)
    if (file.isFile && file.length == GeoGrid.Size * 8L) {
      status = s"Loading the saved $year temperature grid"
      println(status)
      readGrid(file)
    } else {
      status = s"Reading $year observations with Spark"
      println(status)
      val averages = Extraction.yearlyAverages(year, "/stations.csv", s"/$year.csv").toArray
      println(s"$year: ${averages.length} locations with a yearly average")
      status = s"Interpolating the $year temperature grid from ${averages.length} locations"
      println(status)
      val grid = Visualization.buildGrid(averages)
      writeGrid(file, grid)
      grid
    }
  }

  private def writeTiles(root: File,
                         layer: String,
                         year: Year,
                         grid: Array[Double],
                         colors: Iterable[(Temperature, Color)]): Unit = {
    val lookup = Manipulation.asFunction(grid)
    var written = 0
    Interaction.generateTiles[GridLocation => Temperature](Seq(year -> lookup), (tileYear, tile, data) => {
      val file = new File(root, s"target/$layer/$tileYear/${tile.zoom}/${tile.x}-${tile.y}.png")
      if (!file.isFile || file.length == 0L) {
        Visualization.writePng(Visualization2.visualizeGrid(data, colors, tile), file)
        written += 1
      }
    })
    println(s"$layer $year: wrote $written tiles")
  }

  private def gridFile(root: File, year: Year): File = new File(root, s"target/grids/$year.bin")

  private def writeGrid(file: File, grid: Array[Double]): Unit = {
    file.getParentFile.mkdirs()
    val out = new DataOutputStream(new BufferedOutputStream(new FileOutputStream(file)))
    try {
      var i = 0
      while (i < grid.length) {
        out.writeDouble(grid(i))
        i += 1
      }
    } finally out.close()
  }

  private def readGrid(file: File): Array[Double] = {
    val in = new DataInputStream(new BufferedInputStream(new FileInputStream(file)))
    val grid = new Array[Double](GeoGrid.Size)
    try {
      var i = 0
      while (i < grid.length) {
        grid(i) = in.readDouble()
        i += 1
      }
    } finally in.close()
    grid
  }

  private def bind(bindHost: String, requestedPort: Option[Int]): (HttpServer, Int) = {
    val first = requestedPort.getOrElse(8080)
    val last = requestedPort.getOrElse(8099)
    var port = first
    while (port <= last) {
      try {
        val http = HttpServer.create(new InetSocketAddress(bindHost, port), 0)
        http.createContext("/healthz", exchange => respondText(exchange, "ok"))
        http.createContext("/api/status", exchange => respondText(exchange, status))
        http.createContext("/", exchange => serveFile(exchange))
        return (http, port)
      } catch {
        case _: java.net.BindException =>
          if (requestedPort.isDefined)
            throw new IllegalStateException(s"Port $port on $bindHost is already in use")
          port += 1
      }
    }
    throw new IllegalStateException(s"No free TCP port between $first and $last on $bindHost")
  }

  private def respondText(exchange: HttpExchange, body: String): Unit = {
    val bytes = body.getBytes("UTF-8")
    exchange.getResponseHeaders.set("Content-Type", "text/plain; charset=utf-8")
    exchange.getResponseHeaders.set("Cache-Control", "no-store")
    exchange.sendResponseHeaders(200, bytes.length)
    val stream = exchange.getResponseBody
    stream.write(bytes)
    stream.close()
  }

  private def serveFile(exchange: HttpExchange): Unit = {
    val raw = Option(exchange.getRequestURI.getPath).getOrElse("/")
    val decoded = URLDecoder.decode(raw, "UTF-8")
    val relative = if (decoded == "/") "/interaction2.html" else decoded
    if (relative.contains("..")) {
      exchange.sendResponseHeaders(404, -1)
      exchange.close()
    } else {
      val roots = Seq(workDir, new File(".").getCanonicalFile).distinct
      val file = roots.iterator.map(root => new File(root, relative.stripPrefix("/")).getCanonicalFile)
        .find(candidate => roots.exists(root => candidate.getPath.startsWith(root.getPath)) && candidate.isFile)
      file match {
        case None =>
          exchange.getResponseHeaders.set("Cache-Control", "no-store")
          exchange.sendResponseHeaders(404, -1)
          exchange.close()
        case Some(found) =>
          val bytes = Files.readAllBytes(found.toPath)
          exchange.getResponseHeaders.set("Content-Type", contentType(found.getName))
          exchange.getResponseHeaders.set("Cache-Control", "no-store")
          exchange.sendResponseHeaders(200, bytes.length)
          val stream = exchange.getResponseBody
          stream.write(bytes)
          stream.close()
      }
    }
  }

  private def contentType(name: String): String =
    if (name.endsWith(".html")) "text/html; charset=utf-8"
    else if (name.endsWith(".png")) "image/png"
    else if (name.endsWith(".css")) "text/css"
    else if (name.endsWith(".js")) "text/javascript"
    else "application/octet-stream"
}
