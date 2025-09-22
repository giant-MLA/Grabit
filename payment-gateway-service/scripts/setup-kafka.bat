@echo off
echo Setting up Kafka for single broker environment...

REM Create config directory if it doesn't exist
if not exist "config" mkdir "config"

REM Create server properties file with single broker settings
(
echo # Licensed to the Apache Software Foundation (ASF) under one or more
echo # contributor license agreements.  See the NOTICE file distributed with
echo # this work for additional information regarding copyright ownership.
echo # The ASF licenses this file to You under the Apache License, Version 2.0
echo # (the "License"); you may not use this file except in compliance with
echo # the License.  You may obtain a copy of the License at
echo #
echo #    http://www.apache.org/licenses/LICENSE-2.0
echo #
echo # Unless required by applicable law or agreed to in writing, software
echo # distributed under the License is distributed on an "AS IS" BASIS,
echo # WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
echo # See the License for the specific language governing permissions and
echo # limitations under the License.
echo.
echo # see kafka.server.KafkaConfig for additional details and defaults
echo.
echo ############################# Server Basics #############################
echo.
echo # The id of the broker. This must be set to a unique integer for each broker.
echo broker.id=0
echo.
echo # Switch to enable topic deletion or not, default value is false
echo #delete.topic.enable=true
echo.
echo ############################# Socket Server Settings #############################
echo.
echo # The address the socket server listens on. It will get the value returned from 
echo # java.net.InetAddress.getCanonicalHostName() if not configured.
echo #   FORMAT:
echo #     listeners = listener_name://host_name:port
echo #   EXAMPLE:
echo #     listeners = PLAINTEXT://your.host.name:9092
echo #listeners=PLAINTEXT://:9092
echo.
echo # Hostname and port the broker will advertise to producers and consumers. If not set, 
echo # it uses the value for "listeners" if configured.  Otherwise, it will use the value
echo # returned from java.net.InetAddress.getCanonicalHostName().
echo #advertised.listeners=PLAINTEXT://your.host.name:9092
echo.
echo # Maps listener names to security protocols, the default is for them to be the same. See the config documentation for more details
echo #listener.security.protocol.map=PLAINTEXT:PLAINTEXT,SSL:SSL,SASL_PLAINTEXT:SASL_PLAINTEXT,SASL_SSL:SASL_SSL
echo.
echo # The number of threads that the server uses for receiving requests from the network and sending responses to the network
echo num.network.threads=3
echo.
echo # The number of threads that the server uses for processing requests, which may include disk I/O
echo num.io.threads=8
echo.
echo # The send buffer (SO_SNDBUF) used by the socket server
echo socket.send.buffer.bytes=102400
echo.
echo # The receive buffer (SO_RCVBUF) used by the socket server
echo socket.receive.buffer.bytes=102400
echo.
echo # The maximum size of a request that the socket server will accept (protection against OOM)
echo socket.request.max.bytes=104857600
echo.
echo.
echo ############################# Log Basics #############################
echo.
echo # A comma separated list of directories under which to store log files
echo log.dirs=/tmp/kafka-logs
echo.
echo # The default number of log partitions per topic. More partitions allow greater
echo # parallelism for consumption, but this will also result in more files across
echo # the brokers.
echo num.partitions=1
echo.
echo # The number of threads per data directory to be used for log recovery at startup and flushing at shutdown.
echo # This value is recommended to be increased for installations with data dirs located in RAID array.
echo num.recovery.threads.per.data.dir=1
echo.
echo ############################# Internal Topic Settings  #############################
echo # The replication factor for the group metadata internal topics "__consumer_offsets" and "__transaction_state"
echo # For anything other than development testing, a value greater than 1 is recommended to ensure availability such as 3.
echo offsets.topic.replication.factor=1
echo transaction.state.log.replication.factor=1
echo transaction.state.log.min.isr=1
echo.
echo ############################# Log Flush Policy #############################
echo.
echo # Messages are immediately written to the filesystem but by default we only fsync() to sync
echo # the OS cache lazily. The following configurations control the flush of data to disk.
echo # There are a few important trade-offs here:
echo #    1. Durability: Unflushed data may be lost if you are not using replication.
echo #    2. Latency: Very large flush intervals may lead to latency spikes when the flush does occur as there will be a lot of data to flush.
echo #    3. Throughput: The flush is generally the most expensive operation, and a small flush interval may lead to excessive seeks.
echo # The settings below allow one to configure the flush policy to flush data after a period of time or
echo # every N messages (or both). This can be done globally and overridden on a per-topic basis.
echo.
echo # The number of messages to accept before forcing a flush of data to disk
echo #log.flush.interval.messages=10000
echo.
echo # The maximum amount of time a message can sit in a log before we force a flush
echo #log.flush.interval.ms=1000
echo.
echo ############################# Log Retention Policy #############################
echo.
echo # The following configurations control the disposal of log segments. The policy can
echo # be set to delete segments after a period of time, or after a given size has accumulated.
echo # A segment will be deleted whenever *either* of these criteria are met. Deletion always happens
echo # from the end of the log.
echo.
echo # The minimum age of a log file to be eligible for deletion due to age
echo log.retention.hours=168
echo.
echo # A size-based retention policy for logs. Segments are pruned from the log unless the remaining
echo # segments drop below log.retention.bytes. Functions independently of log.retention.hours.
echo #log.retention.bytes=1073741824
echo.
echo # The maximum size of a log segment file. When this size is reached a new log segment will be created.
echo log.segment.bytes=1073741824
echo.
echo # The interval at which log segments are checked to see if they can be deleted according
echo # to the retention policies
echo log.retention.check.interval.ms=300000
echo.
echo ############################# Zookeeper #############################
echo.
echo # Zookeeper connection string (see zookeeper docs for details).
echo # This is a comma separated host:port pairs, each corresponding to a zk
echo # server. e.g. "127.0.0.1:3000,127.0.0.1:3001,127.0.0.1:3002".
echo # You can also specify only one server if you want to use a single zookeeper server
echo zookeeper.connect=localhost:2181
echo.
echo # Timeout in ms for connecting to zookeeper
echo zookeeper.connection.timeout.ms=18000
echo.
echo.
echo ############################# Group Coordinator Settings #############################
echo.
echo # The following configuration specifies the time, in milliseconds, that the GroupCoordinator will delay the initial consumer rebalance.
echo # The rebalance will be further delayed by the value of group.initial.rebalance.delay.ms as new members join the group, up to a maximum of max.poll.interval.ms.
echo # The default value for this is 3 seconds.
echo # We override this to 0 here as it makes for a better out-of-the-box experience for development and testing.
echo # However, in production environments the default value of 3 seconds is more suitable as this will help to avoid unnecessary, and potentially expensive, rebalances during application startup.
echo group.initial.rebalance.delay.ms=0
) > config\server.properties

echo Kafka configuration created at config\server.properties
echo Start Kafka with: bin\windows\kafka-server-start.bat config\server.properties