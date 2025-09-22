@echo off
echo Setting up Kafka in KRaft mode (No ZooKeeper)...

REM Create config directory if it doesn't exist
if not exist "config" mkdir "config"

REM Create KRaft mode server properties file
(
echo # Kafka KRaft Mode Server Configuration (No ZooKeeper)
echo.
echo # Broker and Controller Roles
echo process.roles=broker,controller
echo node.id=1
echo.
echo # Listeners
echo listeners=PLAINTEXT://:9092,CONTROLLER://:9093
echo advertised.listeners=PLAINTEXT://localhost:9092
echo listener.security.protocol.map=PLAINTEXT:PLAINTEXT,CONTROLLER:PLAINTEXT
echo.
echo # Controller settings
echo controller.quorum.voters=1@localhost:9093
echo controller.listener.names=CONTROLLER
echo.
echo # Log directories
echo log.dirs=./kafka-logs
echo.
echo # Replication settings for single node
echo offsets.topic.replication.factor=1
echo transaction.state.log.replication.factor=1
echo transaction.state.log.min.isr=1
echo.
echo # Performance settings
echo num.network.threads=3
echo num.io.threads=8
echo socket.send.buffer.bytes=102400
echo socket.receive.buffer.bytes=102400
echo socket.request.max.bytes=104857600
echo.
echo # Log retention
echo log.retention.hours=168
echo log.segment.bytes=1073741824
echo log.retention.check.interval.ms=300000
echo.
echo # Group coordinator settings
echo group.initial.rebalance.delay.ms=0
) > config\kraft-server.properties

echo.
echo Kafka KRaft mode configuration created at config\kraft-server.properties
echo.

REM Generate cluster ID
echo Generating cluster ID...
for /f "tokens=*" %%i in ('bin\windows\kafka-storage.bat random-uuid') do set CLUSTER_ID=%%i
echo Generated Cluster ID: %CLUSTER_ID%
echo.

REM Format storage
echo Formatting storage directory...
bin\windows\kafka-storage.bat format -t %CLUSTER_ID% -c config\kraft-server.properties
echo.

echo Setup complete!
echo.
echo To start Kafka in KRaft mode:
echo bin\windows\kafka-server-start.bat config\kraft-server.properties
echo.