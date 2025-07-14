#!/bin/bash
find . -type f -name "*.sh" | sort -r |rev | cut -d "." -f2 | cut -d "/" -f1 | rev
