#!/bin/bash

set -e

PROJECT_ID=${1:-"pricepulse-dev"}
REGION=${2:-"us-central1"}

echo "Deploying PricePulse to project: $PROJECT_ID in region: $REGION"

echo "Building and pushing Docker images..."

docker build -f deployments/docker/Dockerfile.ingestion -t gcr.io/$PROJECT_ID/pricepulse-ingestion:latest .
docker push gcr.io/$PROJECT_ID/pricepulse-ingestion:latest

docker build -f deployments/docker/Dockerfile.api -t gcr.io/$PROJECT_ID/pricepulse-api:latest .
docker push gcr.io/$PROJECT_ID/pricepulse-api:latest

docker build -f deployments/docker/Dockerfile.dataflow -t gcr.io/$PROJECT_ID/pricepulse-dataflow:latest .
docker push gcr.io/$PROJECT_ID/pricepulse-dataflow:latest

echo "Creating Pub/Sub resources..."
gcloud pubsub topics create price-data --project=$PROJECT_ID || true
gcloud pubsub subscriptions create price-data-processing --topic=price-data --project=$PROJECT_ID || true

echo "Creating GCS buckets..."
gsutil mb -p $PROJECT_ID gs://pricepulse-raw-data-$PROJECT_ID || true
gsutil mb -p $PROJECT_ID gs://pricepulse-dataflow-temp-$PROJECT_ID || true

echo "Creating BigQuery dataset..."
bq mk --project_id=$PROJECT_ID --location=US price_data || true

echo "Deploying Cloud Run services..."
sed "s/PROJECT_ID/$PROJECT_ID/g" deployments/gcp/cloud-run-ingestion.yaml | gcloud run services replace - --region=$REGION --project=$PROJECT_ID
sed "s/PROJECT_ID/$PROJECT_ID/g" deployments/gcp/cloud-run-api.yaml | gcloud run services replace - --region=$REGION --project=$PROJECT_ID

echo "Setting up IAM permissions..."
gcloud projects add-iam-policy-binding $PROJECT_ID \
    --member="serviceAccount:$(gcloud run services describe pricepulse-ingestion --region=$REGION --project=$PROJECT_ID --format='value(spec.template.spec.serviceAccountName)')" \
    --role="roles/pubsub.publisher" || true

gcloud projects add-iam-policy-binding $PROJECT_ID \
    --member="serviceAccount:$(gcloud run services describe pricepulse-api --region=$REGION --project=$PROJECT_ID --format='value(spec.template.spec.serviceAccountName)')" \
    --role="roles/bigquery.dataViewer" || true

echo "Deployment completed!"

echo "Ingestion Service URL:"
gcloud run services describe pricepulse-ingestion --region=$REGION --project=$PROJECT_ID --format='value(status.url)'

echo "API Service URL:"
gcloud run services describe pricepulse-api --region=$REGION --project=$PROJECT_ID --format='value(status.url)'