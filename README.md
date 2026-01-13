### *Please note that this is a decoupled part of an application. If the code has inconsistencies is because i did some hacking to make it public.*

Realauction has a pretty simple workflow to load data to client-side, but i've never found anything regarding scraping it which is quite strange because i'm pretty sure a lot of constuction companies with high engineer power utilize it to buy cheap land/properties.

This repository serves as a reference implementation for scraping real estate auction data (foreclosures and tax deeds) from county websites powered by the **RealAuction** platform.

It is not designed as a standalone library, but rather as a documentation of the specific reverse-engineering required to handle the platform's ColdFusion session management and HTML obfuscation.

## Core Challenges

Scraping RealAuction sites requires overcoming two specific architectural patterns:

1.  **Server-Side Session Dependency (ColdFusion)**: Data endpoints require a pre-initialized session state.
2.  **Payload Obfuscation**: HTML is returned within JSON objects using custom token replacement.

## Workflow Architecture

### 1. Setup

The target servers operate on Adobe ColdFusion. The application is stateful; the server must know which auction date the user is viewing to populate the correct data into the session scope. You cannot request the data endpoint (`Zmethod=UPDATE`) directly.

**The Protocol:**

1.  **Client Setup**: Initialize an `http.Client` with a `cookiejar`. The server assigns `CFID` and `CFTOKEN` cookies which must be persisted.
2.  **Allocation (Preview)**:
    * **Request**: `GET /index.cfm?zaction=AUCTION&Zmethod=PREVIEW&AUCTIONDATE={DayID}`
    * **Purpose**: This forces the server to allocate memory for the specific `DayID` (Auction Date).
3.  **Retrieval (Update)**:
    * **Request**: `GET /index.cfm?zaction=AUCTION&Zmethod=UPDATE`
    * **Purpose**: Returns the data currently loaded in the user's session scope.
    * **Note**: This request *must* carry the cookies set in the Allocation step.

*Implementation Reference: `LoadAuctionWebsite` in `auction_data.go`.*

### 2. Deobfuscation Engine

To minimize payload size and hinder parsing, the server returns a JSON object where standard HTML tags are replaced with tokens.

**Raw Response:**
```json
{
    "retHTML": "@Arow@C... @E Details...",
    "rlist": "..."
}
```

**Token Map:**
The `DeobfuscateHTML` function from the website javascript maps these tokens back to valid HTML:

| Token | Replacement | Context |
| :--- | :--- | :--- |
| `@A` | `<div class="` | Container start |
| `@B` | `</div>` | Container end |
| `@C` | `class="` | Attribute definition |
| `@E` | `AUCTION` | Keyword |
| `@J` | `p_back="NextCheck=` | Pagination logic |

## Repository Structure

* **`main.go`**: Orchestrates the scraping process. It utilizes a semaphore pattern (`sem` channel) to limit concurrent requests to have a little respect for the servers.
* **`scraper/calendar.go`**: Handles reconnaissance.
    * Generates future dates (`MonthOverhead`).
    * Scrapes the calendar view to extract valid auction dates/`DayID` hashes.
* **`scraper/auction_data.go`**: Contains the core logic.
    * `SetupScrapeClient`: Cookie jar initialization.
    * `LoadAuctionWebsite`: Implements the session hydration logic.
    * `ParseAuctionItems`: Uses `goquery` to extract structured data from the deobfuscated HTML.

## Running the Scraper

The `main.go` file contains a configured example targeting specific counties.

1.  Clone the repository.
2.  Run the entry point:
    ```bash
    go run main.go
    ```

**Configuration:**
Modify the `months_ahead` variable in `main.go` to increase the search window, or adjust `max_concurrency` to change the thread count.

## Disclaimer

This code is provided for educational purposes to demonstrate handling stateful web scraping. Ensure compliance with the `robots.txt` and Terms of Service of any website you interact with.