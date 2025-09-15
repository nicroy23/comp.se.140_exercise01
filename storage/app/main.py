from datetime import datetime
from fastapi import FastAPI
from fastapi.responses import PlainTextResponse
from pydantic import BaseModel

app = FastAPI()

start_time = datetime.now()

class Body(BaseModel):
    log: str

@app.post(
    "/log",
    response_class=PlainTextResponse
)
async def log(body: Body):
    with open("/data/logs.txt", 'a+') as f:
        f.write(f"{body.log}\n")

@app.get(
    "/log",
    response_class=PlainTextResponse
)
async def root():
    try:
        with open('/data/logs.txt') as f:
            file_content = f.read()

        return file_content
    except:
        return ""