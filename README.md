# Articles Backend

A backend service with two endpoints, `GET /articles` and `POST /articles`, built with Go.

## How to Run

Run the command below and wait until the server has started. This may take a while because it also seeds the database with one million articles and a skewed author distribution.

```sh
docker compose up --build
```

## How to Run Tests

The tests are located in the `controller` folder.

```sh
go test -v ./controller
```

## Assessment Checklist

- [x] The backend has two endpoints: `GET /articles` and `POST /articles`
- [x] Seeded with one million articles, where one author owns 30% of them
- [x] Query plans included

## Endpoint Usage

### `GET /articles`

Optional query parameters:

| Parameter | Type   | Description                                         |
|-----------|--------|-----------------------------------------------------|
| `page`    | int    | Page number                                         |
| `limit`   | int    | Number of articles per page                         |
| `query`   | string | Search for keywords in the article title and body   |
| `author`  | string | Filter articles by author name                      |

### `POST /articles`

Request body:

```json
{
    "author_id": "author-00001",
    "title": "Belajar Go",
    "body": "Go itu simpel dan cepat"
}
```

## Candidate Thought Process

When working on this assessment, my first focus was maintainability. I spent most of the first day structuring the project. Since I am used to working with JavaScript projects, I structured it like a JavaScript backend repository, with route grouping, controllers, and repositories. I also used migration files for extensibility.

On the second day, I set up the database and defined the table structure. I followed the table design from the assessment file and added a few extras: indexes, a trigger, and a normalized author name.

I used pagination for the article list. I made this decision because, according to the assessment constraints, the table must be able to hold approximately 50 million articles. Without pagination, performance would be very slow and it would be hard for users to read that much data.

For the author name query problem, I did not have a clear solution. At first, I wanted to group the results by author ID and restructure the API response, but that seemed too complex and I did not think the benefits justified the cost. Instead, I used simple pagination so users can list all articles by querying the author's name.

For the skewed author distribution, I also did not have a specific solution. I think the existing query works fine.

## AI Usage

I used Claude to help with code generation, query generation, and Go syntax, since I am not used to coding in Go. I also used Claude to generate the seed data and to explain queries. I used the Codex agent to set up Docker Compose.

## Mandatory Artifacts

### Query Plans

| Scenario          | Expected rows scanned | Actual rows scanned |
|-------------------|-----------------------|---------------------|
| Unfiltered list   | 20                    | 20                  |
| Author (large)    | 20                    | 20                  |
| Author (long tail)| 20                    | 20                  |
| Keyword query     | 20                    | 20                  |

### AI Failure

I do not think I encountered any AI failures while working on this assessment.

### Git History

```text
da47283 | 2026-12-02 | Ayas | feat: Update database name in Docker Compose and seed script for consistency
ff60017 | 2026-12-02 | Ayas | feat: Add query count functionality with detailed EXPLAIN plans for various scenarios
f54c0c6 | 2026-12-02 | Ayas | feat: Implement pagination for articles retrieval and add count functionality
fa80f52 | 2026-12-02 | Ayas | feat: Add Docker support with Dockerfile and docker-compose, and implement database seeding
23349c5 | 2026-12-02 | Ayas | feat: Refactor article repository interface and add unit tests for article controller
d1a937a | 2026-12-02 | Ayas | feat: Add query plan documentation and improve articles repository code structure
7b4dd99 | 2026-12-02 | Ayas | feat: Add updated_at trigger for articles and enhance explain scripts with updated_at field
454ff71 | 2026-12-02 | Ayas | feat: Add error handling for author not found and improve article selection query
50ebd77 | 2026-12-02 | Ayas | feat: Implement article creation functionality with validation and error handling
6c5c965 | 2026-12-01 | Ayas | feat: Enhance article pagination with filtering by query and author
07299d5 | 2026-12-01 | Ayas | feat: Implement dependency injection
d2bedb6 | 2026-12-01 | Ayas | refactor
5f5fc3d | 2026-12-01 | Ayas | feat: Add article listing functionality with limit parsing and validation
2b919a3 | 2026-12-01 | Ayas | feat: Implement article creation and listing endpoints with database integration
7cbf19c | 2026-12-01 | Ayas | feat: Initialize first sql migration, and install pgxpool library
0c00d31 | 2026-11-30 | Ayas | feat: add and implement postgres driver
f18674d | 2026-11-30 | Ayas | initial commt
```

### AI Session Links

- https://claude.ai/share/c5780e53-f3e3-4190-909c-fa84c1481e5f
- https://claude.ai/chat/510142ff-9ab2-4b0c-a20b-46a5054c2dec