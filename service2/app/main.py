from datetime import datetime
from fastapi import FastAPI
import shutil
from fastapi.responses import PlainTextResponse
import requests
import math

app = FastAPI()

start_time = datetime.now()

@app.get(
    "/status",
    response_class=PlainTextResponse
)
async def root():
    _, _, free = shutil.disk_usage("/")

    curr_datetime = datetime.now()
    curr_datetime_iso = curr_datetime.strftime("%Y-%m-%dT%H:%M:%SZ")
    delta = curr_datetime - start_time
    sec = delta.total_seconds()
    hours = sec / (60 * 60)

    log_str = f"{curr_datetime_iso}: uptime {format(hours, '.2f')} hours, free disk in root: {round(free / (1024**2))} MBytes"

    # Send log to storage service
    requests.post("http://storage:3000/log", json = { "log": log_str })

    with open("/data/vstorage.txt", 'a+') as f:
        f.write(f"{log_str}\n")

    return log_str