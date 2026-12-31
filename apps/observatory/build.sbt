enablePlugins(JavaAppPackaging)

name := "observatory"
executableScriptName := "observatory"
Compile / mainClass := Some("observatory.Main")

// Spark 4 is published for Scala 2.13. Scala 3 support in Spark is still unfinished.
scalaVersion := "2.13.18"

scalacOptions ++= Seq(
  "-feature",
  "-deprecation",
  "-encoding", "UTF-8",
  "-unchecked"
)

// The yearly CSV files are about 2GB. They stay out of this tree.
// Read them from OBSERVATORY_DATA so sbt does not copy them into target.
Compile / unmanagedResources / excludeFilter := HiddenFileFilter || "*.csv"

libraryDependencies ++= Seq(
  "org.apache.spark" %% "spark-sql" % "4.3.0",
  "org.scalatest" %% "scalatest" % "3.2.19" % Test
)

// Spark 4.3.0 is the newest release. These overrides pick the patched jars
// that Trivy requires. Nested copies inside hadoop-client-runtime stay as Spark ships them.
val nettyVersion = "4.2.22.Final"
dependencyOverrides ++= Seq(
  "com.fasterxml.jackson.core" % "jackson-core" % "2.21.10",
  "com.fasterxml.jackson.core" % "jackson-databind" % "2.21.10",
  "com.fasterxml.jackson.core" % "jackson-annotations" % "2.21",
  "com.fasterxml.jackson.dataformat" % "jackson-dataformat-yaml" % "2.21.10",
  "com.fasterxml.jackson.datatype" % "jackson-datatype-jsr310" % "2.21.10",
  "com.fasterxml.jackson.module" %% "jackson-module-scala" % "2.21.10",
  "org.xerial.snappy" % "snappy-java" % "1.1.10.13",
  "at.yawk.lz4" % "lz4-java" % "1.11.4",
  "com.google.guava" % "guava" % "33.8.0-jre",
  "io.netty" % "netty-all" % nettyVersion,
  "io.netty" % "netty-buffer" % nettyVersion,
  "io.netty" % "netty-codec" % nettyVersion,
  "io.netty" % "netty-codec-base" % nettyVersion,
  "io.netty" % "netty-codec-compression" % nettyVersion,
  "io.netty" % "netty-codec-dns" % nettyVersion,
  "io.netty" % "netty-codec-http" % nettyVersion,
  "io.netty" % "netty-codec-http2" % nettyVersion,
  "io.netty" % "netty-codec-socks" % nettyVersion,
  "io.netty" % "netty-common" % nettyVersion,
  "io.netty" % "netty-handler" % nettyVersion,
  "io.netty" % "netty-handler-proxy" % nettyVersion,
  "io.netty" % "netty-resolver" % nettyVersion,
  "io.netty" % "netty-resolver-dns" % nettyVersion,
  "io.netty" % "netty-transport" % nettyVersion,
  "io.netty" % "netty-transport-classes-epoll" % nettyVersion,
  "io.netty" % "netty-transport-classes-kqueue" % nettyVersion,
  "io.netty" % "netty-transport-native-unix-common" % nettyVersion,
  "io.netty" % "netty-transport-native-epoll" % nettyVersion classifier "linux-x86_64",
  "io.netty" % "netty-transport-native-epoll" % nettyVersion classifier "linux-aarch_64"
)

Test / parallelExecution := false

val sparkOpens = Seq(
  "--add-opens=java.base/java.lang=ALL-UNNAMED",
  "--add-opens=java.base/java.lang.invoke=ALL-UNNAMED",
  "--add-opens=java.base/java.lang.reflect=ALL-UNNAMED",
  "--add-opens=java.base/java.io=ALL-UNNAMED",
  "--add-opens=java.base/java.net=ALL-UNNAMED",
  "--add-opens=java.base/java.nio=ALL-UNNAMED",
  "--add-opens=java.base/java.util=ALL-UNNAMED",
  "--add-opens=java.base/java.util.concurrent=ALL-UNNAMED",
  "--add-opens=java.base/java.util.concurrent.atomic=ALL-UNNAMED",
  "--add-opens=java.base/sun.nio.ch=ALL-UNNAMED",
  "--add-opens=java.base/sun.nio.cs=ALL-UNNAMED",
  "--add-opens=java.base/sun.security.action=ALL-UNNAMED",
  "--add-opens=java.base/sun.util.calendar=ALL-UNNAMED",
  "--add-exports=java.base/sun.nio.ch=ALL-UNNAMED",
  "--add-opens=java.security.jgss/sun.security.krb5=ALL-UNNAMED",
  "-Djava.awt.headless=true"
)

Compile / run / fork := true
Compile / run / javaOptions ++= Seq("-Xmx4g") ++ sparkOpens
Compile / run / connectInput := true
Test / fork := true
Test / javaOptions ++= Seq("-Xmx2g") ++ sparkOpens
// CI has no 2 GB of yearly CSVs. The Spark test reads the small fixtures.
Test / envVars := Map(
  "OBSERVATORY_DATA" -> (Test / resourceDirectory).value.getAbsolutePath
)
