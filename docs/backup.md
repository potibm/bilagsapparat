# Backup and restore

An instance keeps everything in its data directory: the SQLite database and the receipts in `uploads/`.
Back up both, plus your configuration (`config/config.local.yaml` or the environment variables).

## Back up

```sh
bilagsapparat database backup <directory>
```

It works while the server is running. Do not copy the `.db` file yourself: in WAL mode the latest changes are in
a second file, and a copy taken during a write can be unusable.

The directory then holds:

| Path                             | Content                                                                      |
| -------------------------------- | ---------------------------------------------------------------------------- |
| `bilagsapparat-<date>-<time>.db` | A complete snapshot of the database per run (time in UTC)                    |
| `uploads/`                       | The receipts. Each run only adds new ones; they are never changed or deleted |

### With Docker

Mount a directory or volume at `/app/backups`. A directory on the host must be writable by user 1000.

```sh
docker run -d --name bilagsapparat \
  -v /srv/bilagsapparat/config:/app/config:ro \
  -v bilagsapparat-data:/app/data \
  -v /srv/bilagsapparat/backups:/app/backups \
  <image>

docker exec bilagsapparat /app/bilagsapparat database backup /app/backups
```

### Schedule

A backup on the same machine does not survive the machine. Copy the directory elsewhere after each run, for
example with `rsync` or [restic](https://restic.net). It contains payout details and receipts, so treat the copy
as confidential.

Once a day is enough for most of the year. During the event, when receipts and cash counts come in all the time,
run it every 15 minutes:

```cron
# outside the event: every night
0 3 * * * docker exec bilagsapparat /app/bilagsapparat database backup /app/backups && rsync -a /srv/bilagsapparat/backups/ backup-host:bilagsapparat/
# during the event: every 15 minutes
*/15 * * * * docker exec bilagsapparat /app/bilagsapparat database backup /app/backups && rsync -a /srv/bilagsapparat/backups/ backup-host:bilagsapparat/
```

Snapshots accumulate. Delete old ones now and then, and keep `uploads/`:

```sh
find /srv/bilagsapparat/backups -maxdepth 1 -name 'bilagsapparat-*.db' -mtime +30 -delete
```

## Restore

Restore with the same or a newer version of Bilagsapparat than the one that made the backup. Everything entered
after the chosen snapshot is lost.

1. Stop the server.
2. Remove the database **including `-wal` and `-shm`**; leftovers of the old database would damage the restored one.
3. Copy the snapshot to `data/bilagsapparat.db` and the receipts to `data/uploads/`.
4. Start the server and open an expense with a receipt to check.

With Docker, choosing the snapshot by its file name:

```sh
docker stop bilagsapparat

docker run --rm --entrypoint sh \
  -v bilagsapparat-data:/app/data \
  -v /srv/bilagsapparat/backups:/app/backups:ro \
  <image> -c '
    set -e
    snapshot=/app/backups/bilagsapparat-20260801-120000.db
    test -f "$snapshot"
    rm -f /app/data/bilagsapparat.db /app/data/bilagsapparat.db-wal /app/data/bilagsapparat.db-shm
    cp "$snapshot" /app/data/bilagsapparat.db
    mkdir -p /app/data/uploads
    cp -R /app/backups/uploads/. /app/data/uploads/
  '

docker start bilagsapparat
```

On a new machine the same steps work with an empty `bilagsapparat-data` volume.

If you changed `app.db_filename`, use that name instead of `bilagsapparat`.

## Test it

A backup that was never restored is a guess. Before the event, restore the latest one into a second instance
with its own data volume and compare a few expenses and receipts.
