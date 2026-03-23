Very Simple latency monitoring setup. 

Key Queries for Grafana visualizations: 

**RPS (line chart)**  
`rate(app_requests_total[1m])`

**P95 latency (line)**  
`histogram_quantile(0.95, rate(app_request_duration_seconds_bucket[1m]))`

**Average latency (line)**  
`rate(app_request_duration_seconds_sum[1m]) 
/
rate(app_request_duration_seconds_count[1m])`
