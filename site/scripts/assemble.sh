#!/usr/bin/env bash
# Copyright (c) 2026 discorgento (https://discorgento.com/)
# SPDX-License-Identifier: MIT

# Assembles _site, what GitHub Pages publishes, from the build in site/dist. Run
# from the root of the repo: by pages.yml to publish, and by site.yml on a PR, so
# a file it cannot find fails there.
set -euo pipefail

mkdir -p _site/assets/screens
# the build: index.html, the hashed script, fonts and images, and what is in site/public
cp -r site/dist/. _site/
# the chunks of earlier builds no build has used for 14 days go; the
# rest are published where the new build has no file of the same name
mkdir -p .static-archive _site/_next/static
find .static-archive -type f -mtime +14 -delete
cp -r --update=none .static-archive/. _site/_next/static/
# the chunks of this build, dated today, join the archive
cp -r site/dist/_next/static/. .static-archive/
cp assets/logo.svg assets/workspace.gif assets/social.png _site/assets/
cp assets/screens/*.png _site/assets/screens/
# the 404 page lives at any depth, so it names the fonts by their absolute path
mkdir -p _site/assets/fonts
cp assets/fonts/*.woff2 _site/assets/fonts/
# the date of the sitemap is the date of the build
sed -i "s|<lastmod>[^<]*</lastmod>|<lastmod>$(date -u +%F)</lastmod>|g" _site/sitemap.xml
# every page of the docs in one file, for the assistants that read the site
{
  echo "# ouija documentation"
  echo
  for f in docs/index.md docs/tutorial/*.md docs/how-to/*.md docs/reference/*.md docs/explanation/*.md; do
    echo "<!-- source: https://github.com/discorgento/ouija/blob/main/$f -->"
    cat "$f"; echo; echo
  done
} > _site/llms-full.txt
touch _site/.nojekyll
