
from fastapi import FastAPI, HTTPException, BackgroundTasks
from fastapi.middleware.cors import CORSMiddleware
from pydantic import BaseModel, Field
from typing import Optional
import sqlite3
import os
import uuid
from datetime import datetime
from pathlib import Path

app = FastAPI(title="Content Packages API", version="1.0.0")
app.add_middleware(CORSMiddleware, allow_origins=["*"], allow_methods=["*"], allow_headers=["*"])

DATABASE_PATH = os.getenv("DATABASE_PATH", "/app/data/content.db")
OUTPUT_DIR = os.getenv("OUTPUT_DIR", "/app/output/packages")
Path(OUTPUT_DIR).mkdir(parents=True, exist_ok=True)
Path(DATABASE_PATH).parent.mkdir(parents=True, exist_ok=True)

def init_db():
    conn = sqlite3.connect(DATABASE_PATH)
    c = conn.cursor()
    c.execute("CREATE TABLE IF NOT EXISTS clients (id TEXT PRIMARY KEY, name TEXT NOT NULL, niche TEXT, tone TEXT, platforms TEXT, created_at TEXT)")
    c.execute("CREATE TABLE IF NOT EXISTS content (id TEXT PRIMARY KEY, client_id TEXT, type TEXT, platform TEXT, caption TEXT, hashtags TEXT, scheduled_date TEXT, status TEXT DEFAULT 'draft', created_at TEXT)")
    conn.commit(); conn.close()

def get_db():
    conn = sqlite3.connect(DATABASE_PATH); conn.row_factory = sqlite3.Row; return conn

class ClientReq(BaseModel):
    name: str
    niche: str = "general"
    tone: str = "professional"
    platforms: list[str] = ["instagram", "twitter"]

class GenReq(BaseModel):
    client_id: str
    month: str = ""
    posts_per_week: int = 5

@app.get("/health")
async def health(): return {"status": "healthy"}

@app.get("/")
async def root(): return {"service": "Content Packages API", "version": "1.0.0"}

@app.post("/clients")
async def add_client(req: ClientReq):
    cid = str(uuid.uuid4())
    conn = get_db()
    c = conn.cursor()
    c.execute("INSERT INTO clients (id, name, niche, tone, platforms, created_at) VALUES (?,?,?,?,?,?)",
        (cid, req.name, req.niche, req.tone, ",".join(req.platforms), datetime.utcnow().isoformat()))
    conn.commit(); conn.close()
    return {"client_id": cid, "message": f"Client {req.name} created"}

@app.get("/clients")
async def list_clients():
    conn = get_db()
    clients = [dict(r) for r in conn.execute("SELECT * FROM clients ORDER BY created_at DESC").fetchall()]
    conn.close(); return {"clients": clients}

@app.post("/clients/{cid}/generate")
async def generate(cid: str, req: GenReq):
    conn = get_db()
    c = conn.cursor()
    c.execute("SELECT * FROM clients WHERE id=?", (cid,))
    client = c.fetchone()
    if not client: conn.close(); raise HTTPException(404, "Client not found")
    month = req.month or datetime.utcnow().strftime("%Y-%m")
    platforms = client["platforms"].split(",")
    sample_captions = [
        "Ready to elevate your {niche} game? Here's our top tip of the week.",
        "Behind the scenes: how we help {niche} businesses grow every day.",
        "3 things every {niche} business needs to know this month.",
        "Case study: How one client doubled their results in 30 days.",
        "Your weekly {niche} insight — what's working right now.",
    ]
    count = 0
    for i in range(req.posts_per_week * 4):
        for plat in platforms:
            caption = sample_captions[i % len(sample_captions)].format(niche=client["niche"])
            hashtags = " ".join([f"#{client['niche'].replace(' ','')}", f"#{plat}", "#business", "#tips", "#growth"])
            day = i // len(platforms) + 1
            sched = f"{month}-{day:02d}"
            cid2 = str(uuid.uuid4())
            c.execute("INSERT INTO content (id, client_id, type, platform, caption, hashtags, scheduled_date, status, created_at) VALUES (?,?,?,?,?,?,?,?,?)",
                (cid2, cid, "carousel", plat, caption, hashtags, sched, "scheduled", datetime.utcnow().isoformat()))
            count += 1
    conn.commit(); conn.close()
    return {"generated": count, "client": client["name"], "month": month}

@app.get("/clients/{cid}/calendar")
async def get_calendar(cid: str, month: str = ""):
    conn = get_db()
    c = conn.cursor()
    if month:
        c.execute("SELECT * FROM content WHERE client_id=? AND scheduled_date LIKE ? ORDER BY scheduled_date", (cid, f"{month}%"))
    else:
        c.execute("SELECT * FROM content WHERE client_id=? ORDER BY scheduled_date", (cid,))
    items = [dict(r) for r in c.fetchall()]
    conn.close(); return {"calendar": items, "total": len(items)}

@app.on_event("startup")
async def startup(): init_db()
