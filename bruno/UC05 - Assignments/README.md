# UC05 - Assignments

Open this folder as a Bruno collection and start the API at `http://localhost:8080`.

The collection contains requests for all assignments, active assignments, historical assignments, assignments by job, assignments by technician, interrupted assignments, and combined filters. It also checks that active assignments combined with `release_reason=INTERRUPTED` return `200 OK`, and that invalid boolean, UUID, and release-reason filters return `400 Bad Request`.

The job and technician requests use valid sample UUIDs. Replace them with IDs present in your database to retrieve matching records. All requests assert `200 OK`; a query with no matching records should return `{"assignments":[]}`.
