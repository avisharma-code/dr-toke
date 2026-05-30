# Dr Toke — Philosophy, Perception & Design Intent

> This document is as important as CLAUDE.md.
> CLAUDE.md tells you what to build.
> This tells you why, and how it should feel.
> Read both before writing a single component.

---

## 0. The Core Tension This Site Navigates

Cannabis in India exists in a paradox.

It is ancient. Vijaya appears in the Atharva Veda. Bhang has been offered to Shiva for 3000 years.
It is sold legally by the government in Varanasi and Jaipur right now, today.
It is simultaneously stigmatized, policed, and misunderstood by the urban middle class.
The brands selling it legally are navigating a grey zone with real legal risk.
The consumers buying it have no reliable information and no community.

Dr Toke exists in that gap.

**The site must feel:**
- Authoritative but not clinical
- Warm but not stoner-coded
- Serious about harm reduction without being preachy
- Respectful of tradition without being kitschy
- Modern without being cold

If someone's conservative parent accidentally lands on this site, they should think "this seems like a serious health information website." If a 22-year-old curious about cannabis lands on it, they should think "finally, someone who actually knows what they're talking about and doesn't treat me like a criminal."

Both reactions are correct. That's the target.

---

## 1. Who Is Actually Coming To This Site

Think about these specific people, not demographics.

**Person A — Priya, 28, Bengaluru**
Works in tech. Has anxiety. Her therapist mentioned CBD. She googled it and found 50 brands with no way to know which are real. She's cautious, educated, skeptical of anything that feels like a scam. She needs: legitimacy signals, verified compliance info, clear dosing guidance. She will leave immediately if the site feels sketchy or overtly "weed culture."

**Person B — Arjun, 24, Delhi**
Smokes occasionally, recreationally. Wants to try edibles. Doesn't know how long they take. Has heard horror stories. He needs: honest ROA information, the golden rule explained clearly, harm reduction without condescension. He already knows what cannabis is — don't explain it to him like he's a child.

**Person C — Dr Sharma, 52, Mumbai**
Ayurvedic practitioner. Curious about whether Vijaya-based formulations from modern brands align with classical texts. Needs: historical accuracy, Sanskrit references respected, modern brands mapped to classical use cases. Will leave if anything feels culturally disrespectful or scientifically sloppy.

**Person D — Ravi, 35, Varanasi**
Drinks bhang lassi every Shivaratri. Wants to try a hemp supplement for joint pain. Needs: a clear explanation of the difference between traditional bhang and modern CBD products, in plain language. Hindi support eventually.

**Person E — Meera, 40, NRI returning to India**
Used CBD in the UK. Wants to know what's available legally in India. Needs: a comparison to what she knows, clear legality status, trustworthy brand guidance. Time-poor, needs information fast.

Every page must work for all five of these people simultaneously.

---

## 2. The Perception Hierarchy

When someone lands on Dr Toke, they form impressions in this order. Each must be earned before the next matters.

### 2.1 First 3 seconds — Is this legitimate?
Signals needed:
- Typography that reads as editorial, not hustle
- Color palette that reads as earthy/botanical, not neon/party
- Disclaimer visible immediately — this signals seriousness, not weakness
- Logo that feels considered, not clipart
- No popups. No cookie banners interrupting. No immediate email ask.

If this fails, they leave. Nothing else matters.

### 2.2 First 30 seconds — Is this for me?
Signals needed:
- Headline that speaks to a problem they actually have ("Navigate India's Cannabis Economy" — they feel lost, this speaks to that)
- Subheadline that explains what they get ("Verified brands. Legal guides. Harm reduction first.")
- Stats that establish credibility (12+ verified brands, 10 states covered)
- No jargon they don't know yet

### 2.3 First 3 minutes — Can I trust this?
Signals needed:
- Brand cards show compliance badges (Ayush, FSSAI) with a way to verify
- "Last verified" dates on data — shows ongoing maintenance, not abandoned
- State legal guide that acknowledges nuance ("grey zone" states included honestly)
- The harm reduction content doesn't feel like CYA legal boilerplate — it feels like someone who actually cares

### 2.4 Return visit — Do I come back?
Signals needed:
- New products added (30 launched last month per Junaid's intel)
- Content updated when laws change
- Community eventually (onion tier)
- Survey — they feel heard

---

## 3. Implicit vs Explicit Design Principles

This is the most important section for how to build individual components.

### 3.1 Never ask for what you can earn

**Email:**
Do not put an email field on the survey. Do not put a newsletter signup in the hero. Do not ask for email anywhere in Phase 1.

Instead: The survey thank-you screen says "We'll publish aggregate results publicly." Build a page at `/survey/results` that shows live aggregate data. People who want to follow the oil product will bookmark it or check back. They'll give you their email when they trust you — which happens after they've used the site, not before.

When email capture is eventually added (Phase 2), it goes at the *bottom* of a full article page, after someone has read 1500 words and decided you're worth following. Never above the fold. Never as a popup. Never as a condition of accessing content.

**The principle:** Earn attention before asking for contact details. Earn contact details before asking for money.

### 3.2 Compliance badges must be verifiable in one click

Every Ayush badge links to `https://ayush.gov.in` with a tooltip that says "Verify this registration." Every FSSAI badge links to `https://foscos.fssai.gov.in`. 

The badge alone means nothing to Priya — she doesn't know what Ayush means. The tooltip + link teaches her AND gives her the agency to verify it herself. This is the difference between a claim and a credential.

### 3.3 The legal disclaimer is not a liability shield — it's editorial voice

Most sites write disclaimers like lawyers wrote them. Ours is written like a friend who happens to know the law:

> "Educational resource only. Dr Toke doesn't sell products. What's legal depends on where you are in India — this guide helps you figure that out. Not medical advice."

Short. Plain. Human. Still legally sound. The difference matters because Priya reads it and thinks "okay, these people are being straight with me" rather than "okay, this is CYA boilerplate."

### 3.4 Every "grey zone" is explained, not papered over

Maharashtra is a grey zone. We say so clearly. We explain *why* it's grey (Ayush brands operate, no bhang license, enforcement varies). We don't pretend it's either legal or illegal because it's neither.

This honesty is the site's credibility engine. The moment we oversimplify a state's legal status to make the guide look cleaner, we lose the trust of anyone who actually lives there.

### 3.5 Harm reduction content has authority, not anxiety

Bad version: "WARNING: Cannabis can cause anxiety, paranoia, and psychosis. Do not consume if..."

Good version: "If anxiety hits — and it might — here's what's actually happening in your body and here's what works. You cannot fatally overdose on cannabis. It will pass. Here's how to move through it faster."

The bad version makes people more anxious. The good version makes them more prepared. We write the good version.

### 3.6 Reviews must be verified before they're trusted — but the mechanism is invisible to the user

The review system (Phase 2) works like this technically: user clicks affiliate link → purchases on brand site → brand generates order token → user submits review with token → we verify hash → review marked verified.

What the user sees: a ✓ Verified Purchase badge. Nothing about tokens or hashes.

What the user does NOT see: any gate asking them to "prove their purchase" before leaving a review. The token is captured at click time, stored in localStorage, retrieved automatically when they come to review. The verification is invisible.

Unverified reviews can still be left — they show with a different badge. This is important: if someone had a bad experience but didn't buy through us, they should still be able to share it. We just signal which reviews are purchase-verified and which aren't.

### 3.7 Affiliate links are disclosed but not foregrounded

We disclose that brand links may be affiliate links — a small "₹ affiliate" label on the button, explained in a single line in the footer: "We earn a small commission when you buy through our links, at no cost to you. This never influences our editorial assessments."

We do not put this disclosure in a banner. We do not make it a popup. We don't repeat it on every card. Once in the footer, once in the about page. Users who care can find it. Users who don't care aren't pestered with it.

---

## 4. How Each Frame (Page/Section) Must Be Considered

### 4.1 Homepage

**Job:** Convert a confused first-time visitor into someone who understands what the site is and trusts it enough to go deeper.

**What it must NOT do:** Overwhelm. The homepage is not a dashboard. It is not a product catalog. It is a front door that says "come in, here's what's inside."

**Specific considerations:**
- Hero text "Like PC Mag, but for Vijaya" — this is for the people who get the reference. It signals "editorial, not retail" to anyone who knows what PC Mag is.
- The stats bar (12+ brands, 10 states, etc.) exists to answer "why should I trust this over a Google search" in 3 seconds.
- The legal framework strip (NDPS, Ayush, Hemp Policy, Excise) is not for lawyers. It's for Priya who has never heard of the NDPS Act and needs a 2-sentence orientation before anything else makes sense.
- Brand cards on homepage show 3-4 featured brands max. Not all 12. The full directory is one click away. Homepage cards are a taste, not a meal.

### 4.2 Brand Directory

**Job:** Help someone identify which brand is right for their specific situation and give them everything they need to make a confident decision.

**What it must NOT do:** Look like a paid listing page. Every brand gets the same card size and information format regardless of whether they have an affiliate program.

**Specific considerations:**
- Filter state persists in URL. If Arjun finds the "edibles" filter and wants to share it with a friend, the URL `drtoke.in/brands?filter=edibles` works. This is a respect-for-the-user detail that most sites get wrong.
- "Last verified: May 2025" on every card. This tells the user the data is maintained. A site with no dates could have been built in 2019 and never updated.
- The "How to verify" tooltip on compliance badges is the most important trust feature on this page. Do not ship without it.
- Brand description is written from consumer perspective, not brand perspective. "BOHECO is India's pioneer hemp brand, Ratan Tata-backed, 39+ products" — not "BOHECO is committed to providing premium quality hemp wellness solutions." One reads like a friend telling you about a brand. The other reads like a press release.

### 4.3 State Legal Guide

**Job:** Answer "is this legal where I live" in 30 seconds without requiring law school.

**What it must NOT do:** Oversimplify to the point of being wrong, or be so nuanced it's unusable.

**Specific considerations:**
- Status colors carry meaning: green = buy at a government shop right now, amber = it exists but be careful, red = don't. These must be consistent with their meaning throughout the site.
- The featured Delhi NCR card matters specifically because that's where most of the team is and most of the initial audience will be. Show them their state first.
- "Last verified" dates here are more critical than anywhere else on the site. Laws change. A state that was grey last year might have licensed shops now. Or the reverse. The date signals "this was checked recently" and also implicitly asks the community to tell us when things change.
- Each card should eventually link to the state excise department URL. Some exist now, some don't. Placeholder is fine — mark as "excise portal pending" rather than leaving it empty.

### 4.4 ROA Guide

**Job:** Teach harm reduction through science, not warnings.

**What it must NOT do:** Lecture. Nobody learns when they feel lectured.

**Specific considerations:**
- The comparison table format (onset/duration/bioavailability) is informational but not emotional. The "best for" column is where the personality goes — "Festivals, social settings, experienced users" reads like a recommendation from someone who knows.
- The Golden Rule callout must be visually impossible to miss. It's the single most important piece of harm reduction information on the entire site. Yellow/gold left border, prominent text, placed immediately after the edibles row.
- Bioavailability percentages are ranges, not exact numbers. We don't pretend precision we don't have. "~6-20%" is honest. "15%" would be a false claim.

### 4.5 Education Hub

**Job:** Phase 1 — plant seeds. Phase 2 — become a resource library.

**What it must NOT do in Phase 1:** Promise full articles that don't exist yet.

**Specific considerations:**
- Phase 1 cards are teasers with substantive enough content to be useful standalone. Someone reading "Harm Reduction 101" should come away knowing the 4-7-8 breathing technique and what to do if anxiety hits — even without a full article.
- "Read more" buttons on cards should not 404. In Phase 1, if the full article doesn't exist, the button doesn't appear. A card without a "read more" is better than a 404.
- The COA reading card must link to an actual NABL lab database and the Ayush/FSSAI verification portals. These are the most actionable links on the site.

### 4.6 Survey

**Job:** Collect formulation preference data for the oil product while making users feel heard.

**What it must NOT do:** Feel like a data extraction exercise.

**Specific considerations:**
- Four steps maximum. Each step is one question. Never two questions on one screen.
- Progress bar fills left to right — not dots, not numbers. Filling feels like progress. Counting feels like a chore.
- Step transitions slide in from right, previous slides out left. This directional animation communicates "you are moving forward" subliminally.
- The thank you screen reflects their choices back to them: "Full Spectrum for sleep at ₹1,500-3,000 in hemp seed oil." This is not just confirmation — it makes them feel like they made a considered decision. It builds investment in the product before it exists.
- No email ask on the survey. No name. No "sign up for updates." The value exchange is: they give us data, we give them a good product eventually. That's the deal. Make it implicit.
- Survey results page at `/survey/results` shows aggregate data publicly. Running totals. "482 people prefer broad spectrum. 61% want hemp seed oil carrier." This is both useful to the audience AND a marketing signal to potential brand partners.

---

## 5. Voice and Tone

### What we sound like
A knowledgeable friend who happens to have done serious research. Not a doctor. Not a stoner. Not a lawyer. Not a brand.

Characteristics:
- Direct. Short sentences where possible.
- Honest about uncertainty. "Enforcement is inconsistent" rather than "it is illegal" or "it is fine."
- Respects the user's intelligence. Doesn't over-explain things they clearly already know.
- Uses Hindi/Hinglish terms where they're the natural choice (bhang, thandai, Vijaya, charas) — not translated unnecessarily.
- Never uses the word "cannabis" 47 times when mixing in "Vijaya," "hemp," "bhang" would be more natural and accurate.

### What we do NOT sound like
- A brand selling you something
- A government health warning
- A Reddit post
- A dispensary in Colorado
- A wellness influencer

### Specific language rules
- "Harm reduction" not "safety tips"
- "Verified purchase" not "confirmed buyer"
- "Route of administration" is fine — this audience is educated enough
- "Vijaya" when referring to the Ayurvedic/classical framing
- "Cannabis" in legal/NDPS context
- "Hemp" for the sub-0.3% THC industrial products
- "Bhang" for the traditional leaf preparation — never "marijuana" or "weed" anywhere on the site
- "Grey zone" not "illegal" for Maharashtra, Karnataka
- "Onset time" not "how long it takes to kick in" (we can be precise)

---

## 6. What Trust Looks Like At Each Stage

### Site has 0 reviews, launched yesterday
Trust comes from: data quality, verification links, editorial voice, design seriousness, disclaimer language.

### Site has 50 reviews, 3 months old
Trust comes from: mix of verified/unverified reviews with clear labeling, response to negative reviews (if brand responds via platform), survey results page showing real data.

### Site has community, 1 year old
Trust comes from: community self-policing, long-form editorial content, brand relationships that don't compromise editorial independence, track record of updating data when things change.

The site must be architected for Year 1, not just launch day.

---

## 7. What The Site Explicitly Does Not Do

State these clearly because Claude Code should never add these features:

- Does not sell products directly
- Does not let brands edit their own listings (editorial independence)
- Does not show "sponsored" content in the same format as editorial content
- Does not require login to read any content (clearnet)
- Does not gate educational content behind email
- Does not run retargeting ads
- Does not have a chatbot
- Does not have a recommendation quiz that ends in an affiliate link ("find your perfect CBD")
- Does not rank brands by affiliate commission rate
- Does not claim any product cures or treats any medical condition
- Does not publish user-submitted content without moderation

---

## 8. The Long Game

The website is step one of three:

**Step 1 (now):** Build the audience and the data. The survey is market research. The community is a focus group. The brand directory is a database of competitors and potential partners.

**Step 2 (6-12 months):** Launch the oil. The audience already exists. The formulation is informed by 1000+ survey responses. The brand relationships mean you can get manufacturing advice. The platform means you can review your own product honestly (with full disclosure).

**Step 3 (12-24 months):** The platform becomes the standard reference for Indian cannabis consumers. Brands want to be listed. Brands pay for verified listings. The community is self-sustaining on the onion tier. The clearnet site is the gateway.

Every decision made in Phase 1 either supports or undermines this arc. Features that make quick money but damage trust (paid rankings, undisclosed affiliates, fake reviews) destroy Step 3. Every design decision should be evaluated against: "does this serve the person using the site right now AND the platform we're building for Year 2?"

---

## 9. For Claude Code Specifically

When you are building a component and you have a choice between two implementations, ask:

1. Does this serve Priya (skeptical, educated, cautious)?
2. Does this serve Arjun (knows what he's doing, wants honest info)?
3. Does this serve Dr Sharma (traditional knowledge, deserves respect)?

If yes to all three — build it that way.

If a feature requires a tradeoff, surface it to the developer rather than making the decision silently. A comment in the code saying "// NOTE: email capture here would improve survey followup but conflicts with PHILOSOPHY.md Section 3.1 — flagging for team decision" is the right move.

The philosophy is the boss. The spec is the plan. When they conflict, flag it — don't resolve it unilaterally.
