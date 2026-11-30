[ ] TODO: Test cases for folders that update and change

[ ] TODO: Naming confusion, "directory" or "folder", spread throughout codebase, fix it!

[ ] TODO: Create banhammer for user-logon

[ ] TODO: Implement reading user records via env vars

[ ] TODO: Once rewritten to golang, update permissions system to use URI scheme for permissions everywhere

[ ] TODO: Protect sensitive data like user data at rest and clear data on exit. create a manual test with core dump.

[ ] TODO: Experiment with building an "Embedded configuration" that relies on appended bytes to the executable

[ ] TODO: Make it easy to run and configure ffs via command-line

[ ] TODO: Fix background upload for mobile applications

[ ] TODO: Use pre-calculated chunking for uploaded files and parallelize upload streaming

[ ] TODO: Support folder upload

[ ] TODO: Create manual test with full disk

[ ] TODO: Customizable log configuration. Log levels, file outputs, log rotation, etc.

[ ] TODO: Implement "recursive search" file search

[ ] TODO: Side view of files when in media mode ("playlist mode")

[ ] TODO: Util around file operations to handle issue with eg bad partionioned data

[ ] TODO: Add `Config`/`Admin` tab that can auto-generate config for a new installation

[ ] TODO: Built-in `docs` page

[ ] TODO: Automate changelog of features and fixes

[ ] TODO: Debug nav tab enabled in dev mode

[ ] TODO: Automate set-up of test bench

[ ] TODO: Test thumbnail with moov atom at end of stream while input streaming via stdin

[>] TODO: Test thumbnail with too long name (256+, `getconf MAX_NAME /`)

[>] TODO: Test thumbnail with path too long (4096+, `getconf MAX_PATH /`)

[>] TODO: Ensure that pre releases include latest HTML/JS/CSS

[ ] TODO: Create a get-ffs executable file that downloads the latest `ffs` release that works on your machine and runs it.

[ ] TODO: debugging API for e.g. changing modtime of thumbnails and debug menu popup in dev mode

[ ] TODO: Redesign of thumbnail prioritization
Use a slow and fast lane for thumbnails with waiting gothreads on the fast lane and slow ones doing some operations, but prioritizing fast lane
  * Only run on root, discovered folders, and their subfolders
