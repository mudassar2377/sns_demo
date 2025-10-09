#!/bin/bash
set -e

echo "Starting the application..."
workdir="/usr/src/app/Smart_Car_Demo"
cd $workdir

echo "Lets see what type of variables are passed to this container"

echo "sandbox: " ${sandbox}
echo "https: " ${https}
echo "httpsonly: " ${httpsonly}
echo "mecplatform: ${MEEP_MEP_NAME}"
echo "appid: " ${MEEP_APP_ID}

./estimed_demo