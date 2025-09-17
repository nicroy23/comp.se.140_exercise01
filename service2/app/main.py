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

    curr_date = datetime.now().isoformat()
    curr_time = datetime.now()
    delta = curr_time - start_time
    sec = delta.total_seconds()
    hours = sec / (60 * 60)

    log_str = f"{curr_date}: uptime {format(hours, '.2f')} hours, free disk in root: {round(free / 1000000)} MBytes"

    # Send log to storage service
    requests.post("http://storage:3000/log", json = { "log": log_str })

    with open("/data/vstorage.txt", 'a+') as f:
        f.write(f"{log_str}\n")

    return log_str