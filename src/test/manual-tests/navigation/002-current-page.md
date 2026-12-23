# Manual Test: Current Page Handling

## Prerequisites

- None

## Steps

**Refreshing the page brings up the same current page**

Go to second, third, etc. page. Refresh.

We are on the same page as before refresh

**Backclick from second page goes to prior page**

Go to first page, then go to the second, then backclick.

We end up in first page.

**Going back up from folder with backclick ends in same page as before**

Go into second page, find a directory, click it, then backclick.

You are displayed the second page.

**Going negative or over max in current page (e.g. file deletion) shows nearest page**

Manually edit the url param to be `10000` when that page does not exist and refresh.

The last page is shown.

Manually edit to `-1` and refresh.

The first page is shown.
