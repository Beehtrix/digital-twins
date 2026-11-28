# Git clone serving

Write real bare repos from events with go-git (exact author and committer dates), serve them with `git http-backend`. Clones and the APIs agree on SHAs and dates. Later, pushes via a `post-receive` hook become events.
