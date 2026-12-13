# Seeing the current rate

GitHub only reports cumulative counts, so a single run cannot tell you
whether downloads are speeding up. Two options help:

```bash
# per-release totals, age in days and lifetime downloads/day
./githubdownloadcount-go -user=username -project=projectname -summary

# save counts, then run again later (cron works well) to see the change
# and downloads/day since the previous run
./githubdownloadcount-go -user=username -project=projectname -snapshot=counts.json
```

All releases are fetched (paginated). Set `GITHUB_TOKEN` to use
authenticated requests and a higher API rate limit.

@[:markdown](plot.md)

@[:markdown](serve.md)

@[:markdown](static.md)
