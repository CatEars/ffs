#!/bin/bash

cat > ./src/goapp/website/templates/base.personal.html << EOF
<script src="//cdn.jsdelivr.net/npm/eruda"></script>
<script>
    eruda.init();
</script>
EOF
