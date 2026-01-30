#!/bin/bash
set -e

echo "Waiting for Kafka to be ready..."
sleep 10

# Kafka broker address
KAFKA_BROKER="localhost:9092"

# Create topics with specific configurations
echo "Creating Kafka topics..."

# Account events
kafka-topics --create \
  --bootstrap-server $KAFKA_BROKER \
  --topic account.created \
  --partitions 3 \
  --replication-factor 1 \
  --config retention.ms=604800000 \
  --config cleanup.policy=delete \
  --if-not-exists

# Transaction events
kafka-topics --create \
  --bootstrap-server $KAFKA_BROKER \
  --topic transaction.requested \
  --partitions 5 \
  --replication-factor 1 \
  --config retention.ms=604800000 \
  --config cleanup.policy=delete \
  --if-not-exists

kafka-topics --create \
  --bootstrap-server $KAFKA_BROKER \
  --topic transaction.completed \
  --partitions 5 \
  --replication-factor 1 \
  --config retention.ms=604800000 \
  --config cleanup.policy=delete \
  --if-not-exists

kafka-topics --create \
  --bootstrap-server $KAFKA_BROKER \
  --topic transaction.failed \
  --partitions 5 \
  --replication-factor 1 \
  --config retention.ms=604800000 \
  --config cleanup.policy=delete \
  --if-not-exists

# Ledger events (critical: ordered by account_id)
kafka-topics --create \
  --bootstrap-server $KAFKA_BROKER \
  --topic ledger.entry.appended \
  --partitions 5 \
  --replication-factor 1 \
  --config retention.ms=604800000 \
  --config cleanup.policy=delete \
  --if-not-exists

# Balance projection events (compacted to keep latest state)
kafka-topics --create \
  --bootstrap-server $KAFKA_BROKER \
  --topic balance.updated \
  --partitions 5 \
  --replication-factor 1 \
  --config cleanup.policy=compact \
  --config min.compaction.lag.ms=60000 \
  --if-not-exists

# Dead Letter Queue (DLQ) topics
kafka-topics --create \
  --bootstrap-server $KAFKA_BROKER \
  --topic dlq.transaction \
  --partitions 3 \
  --replication-factor 1 \
  --config retention.ms=2592000000 \
  --if-not-exists

kafka-topics --create \
  --bootstrap-server $KAFKA_BROKER \
  --topic dlq.ledger \
  --partitions 3 \
  --replication-factor 1 \
  --config retention.ms=2592000000 \
  --if-not-exists

kafka-topics --create \
  --bootstrap-server $KAFKA_BROKER \
  --topic dlq.balance \
  --partitions 3 \
  --replication-factor 1 \
  --config retention.ms=2592000000 \
  --if-not-exists

echo "Listing all topics:"
kafka-topics --list --bootstrap-server $KAFKA_BROKER

echo "Topic details:"
kafka-topics --describe --bootstrap-server $KAFKA_BROKER

echo "Kafka topics created successfully!"
