#!/bin/bash
curl -s -b $C -c $C -X $1 -H 'X-Taskiem-Request: 1' -H 'content-type: application/json' ${3:+-d "$3"} localhost:18090$2
