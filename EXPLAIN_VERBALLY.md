# Dr Toke — What I Built (talking points)

> My notes for explaining the project out loud. Read top to bottom.

---

## Open with this (the 20-second version)

"Dr Toke is a cannabis price-comparison and education site for India — like
Wirecutter, not a shop. We never sell anything. I built the **backend**: it pulls
products from ~14 real Indian hemp stores, cleans all that messy data into one
catalogue, works out the true value of each product as **rupees per mg of
cannabinoid**, and serves it as an API. The frontend is a separate piece that just
reads my API and draws the site."

---

## The languages (if they ask)

- **Backend = Go.** The engine. The API and the data pipeline. This is the heart.
- **Database = PostgreSQL.** Where the cleaned catalogue lives.
- **Frontend = TypeScript / React (Next.js).** That's the designers' job, not mine.

One-liner: *"Backend's in Go, database is PostgreSQL, frontend is React."*

---

## How it's shaped (the architecture, in plain words)

Say it as a 5-step story:

1. **Scrape** — my code visits ~14 hemp stores and grabs their raw product listings.
2. **Clean** — a pipeline figures out what each product actually is: category
   (oil / edible / topical), how much CBD and THC is in it, the size, the price.
3. **Value** — it calculates **₹ per mg** so you can compare a ₹500 product against
   a ₹5,000 one fairly, and ranks them cheapest-value first.
4. **Store** — all the clean data goes into the PostgreSQL database.
5. **Serve** — the API hands that data out as JSON. The frontend reads it and renders it.

**The big idea:** the frontend and backend are **two separate programs** that only
talk over the internet (HTTP/JSON). So the designers can redesign the whole site,
change anything visual, and my backend never has to change. They build the
shop window; I run the warehouse behind it.

---

## What was actually hard (why the backend is the heart)

"The data from these stores is a mess — wrong categories, missing dosages, the same
product listed three times, prices attached to the wrong size. The hard part wasn't
serving the data, it was **cleaning it** and getting the **₹/mg math right**. I had
to fix things like a product copy saying 'no need to vape' accidentally tagging a
pill as vapeable, or a 50/50 CBD-THC product showing as CBD-only because of a number
bug. All those fixes are locked in with automated tests so they can't break again."

Numbers I can quote: **~4,300 products, ~146 brands, ~960 directly comparable** by ₹/mg.

---

## What the designers need from me (the handoff)

"Everything they need is three things:
1. **One web address** (the API URL) — set as a single setting.
2. **A list of endpoints** — for the public site it's basically: get all products,
   get the comparison table, get brands, get state legal info. No login or key needed.
3. **One command to run the whole thing locally.**

They do **zero** data work — no cleaning, no price math. They receive finished,
priced, ranked products and just style them. They can redesign every page freely;
as long as they call the same endpoints, nothing breaks."

---

## If asked "is it done?"

"The backend is built, running, and tested end-to-end — the catalogue, the value
ranking, the sorting, the community/login layer, all of it. The current frontend is
a working placeholder that proves the API works — it's **meant to be replaced** by
the designers' real design. That's the next step, and it's their part."

---

## If asked "why Go / why split it like this?"

- **Why Go:** fast, handles lots of scraping and traffic at once, ships as one
  clean binary. Right tool for a data engine.
- **Why split frontend/backend:** so the site can be redesigned anytime without
  risking the data engine, and so the backend can later run privately (Tor) while
  the public site stays on a normal host. No single point of failure.

---

## The full technical detail

If anyone wants the real depth — every endpoint, the exact stack, the data flow
diagram — it's all in **`BACKEND_HANDOFF.md`**. Send them that file.
