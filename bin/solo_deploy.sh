#!/usr/bin/env zsh

IPS_FILE=${1:-ips_4.txt}

SERVER_PID_FILE=server.pid
MAXPEERNUM=$(awk 'END {print NR}' ${IPS_FILE})

SERVER_PID=$(cat "${SERVER_PID_FILE}");
if [ -z "${SERVER_PID}" ]; then
    echo "Process id for servers is written to location: {$SERVER_PID_FILE}"
    if [ ! -f "./server" ]; then
        go build ../server/
    fi
    int=1
    while (( $int<=$MAXPEERNUM ))
    do
	    ./server -id $int -log_dir=./serverLog -log_level=info -algorithm=hotstuff &
	    echo $! >> ${SERVER_PID_FILE}
	    let "int++"
    done
else
    echo "Servers are already started in this folder."
    exit 0
fi
