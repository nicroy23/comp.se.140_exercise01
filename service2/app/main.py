from datetime import datetime, timezone
from fastapi import FastAPI
import shutil
from fastapi.responses import PlainTextResponse

app = FastAPI()

start_time = datetime.now()

@app.get(
    "/",
    response_class=PlainTextResponse
)
async def root():
    _, _, free = shutil.disk_usage("/")

    curr_date = datetime.now().isoformat()
    curr_time = datetime.now()
    delta = curr_time - start_time
    sec = delta.total_seconds()
    hours = sec / (60 * 60)

    return f"{curr_date}: uptime {format(hours, '.2f')} hours, free disk in root: {free / 1000000} MBytes"