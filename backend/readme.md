## Features 
- Uploading video 
- Transcoding ( server shouldnt go down when transcoding )
- Creating Clips  
- Inerting Clips 
- DRM support 


- Storage - S3
- Prometheus , Grafana
- Kubernetes
- Elastic search 
- PSQL
- Kafka ( queuing )
- CDN
- Adaptive bitrate

# Explore
- KEDA 
- Dead letter queue for corrupt file

Distributed Tracing (OpenTelemetry + Jaeger): Prometheus tracks system metrics, but distributed tracing is required to track a request's 
journey across API Gateway -> Message Queue -> Transcoding Worker -> S3 -> DB.
 
QoE (Quality of Experience) Analytics: Tracking player startup latency, re-buffering ratios, bitrate switches, and video playback error rates.


Scalable writes , reads 
