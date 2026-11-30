# Solution design

This document describes the solution design for how FFS generates thumbnails

## Prioritized (fast) thumbnail generation vs. Slow thumbnail generation

There is a "fast" prioritized channel and a "slow" low prio channel.

Thumbnail generation requests on the fast channel are always handled before the slow ones. 

Slow requests that have begun processing are NOT aborted in favor of newer fast requests.

## Background workers

Background workers are split into two groups. A fast group, and a slow group. 

The fast group ONLY handles fast requests and will wait until such requests arrive.

The slow group handles BOTH fast requests and slow requests, but prioritize fast requests.

## Triggered on user navigation and root folder, and extended to subfolders

"Triggering" a navigation event will create fast thumbnail requests for all relevant files that do not have a thumbnail already in the folder the user navigates to.

A navigation event will additionally search all subfolders and generate slow thumbnail requests.

An automated timer will generate a navigation event in the root folder.

## Thumbnail lifetime

Thumbnails are stored in a cache folder.

Whenever a thumbnails is loaded, its modtime is updated to indicate that it is not stale.

An automated timer garbage collects stale thumbnails.

## Power off

The system can be configured to be turned off.

# High level description

By only triggering on navigation, we ensure that thumbnails are only generated for relevant files.

By reaching into subfolders, we prepare the system to generate files for "likely candidates".

These likely candidates have lower prioritiy than any subsequent navigation.

By using a fast lane like this, we can prioritize what the user is actually viewing.

Folders that the user only interacts with every once in a while will not unnecessarily clog up drive space or use unnecessary CPU cycles. E.g. the "FFS on home folder" issue.
