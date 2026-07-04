#!/bin/bash
# Inject SBC configuration from environment variables into vars.xml.

VARS_FILE="/usr/local/freeswitch/conf/vars.xml"

if [ -f "$VARS_FILE" ]; then
  [ -n "$SBC_ADDRESS" ]    && sed -i "s|sbc_address=127.0.0.1|sbc_address=${SBC_ADDRESS}|" "$VARS_FILE"
  [ -n "$SBC_REGISTER" ]   && sed -i "s|sbc_register=false|sbc_register=${SBC_REGISTER}|" "$VARS_FILE"
  [ -n "$SBC_USERNAME" ]   && sed -i "s|sbc_username=voiceagent|sbc_username=${SBC_USERNAME}|" "$VARS_FILE"
  [ -n "$SBC_PASSWORD" ]   && sed -i "s|sbc_password=changeme|sbc_password=${SBC_PASSWORD}|" "$VARS_FILE"
  [ -n "$SBC_AUTH_CALLS" ] && sed -i "s|sbc_auth_calls=false|sbc_auth_calls=${SBC_AUTH_CALLS}|" "$VARS_FILE"
  [ -n "$EXTERNAL_RTP_IP" ] && sed -i "s|external_rtp_ip=\$\${local_ip_v4}|external_rtp_ip=${EXTERNAL_RTP_IP}|" "$VARS_FILE"
  [ -n "$EXTERNAL_SIP_IP" ] && sed -i "s|external_sip_ip=\$\${local_ip_v4}|external_sip_ip=${EXTERNAL_SIP_IP}|" "$VARS_FILE"
  [ -n "$ESL_PASSWORD" ]   && sed -i "s|esl_password=ClueCon|esl_password=${ESL_PASSWORD}|" "$VARS_FILE"
  [ -n "$TRUNK_USER_1" ]   && sed -i "s|trunk_user_1=voiceagent|trunk_user_1=${TRUNK_USER_1}|" "$VARS_FILE"
  [ -n "$TRUNK_PASS_1" ]   && sed -i "s|trunk_pass_1=changeme|trunk_pass_1=${TRUNK_PASS_1}|" "$VARS_FILE"
  if [ -n "$MEDIA_GATEWAY_HOST" ]; then
    sed -i "s|media_gateway_ws=ws://voice-gateway.unifiedvoice.svc.cluster.local:8080/ws|media_gateway_ws=ws://${MEDIA_GATEWAY_HOST}/ws|" "$VARS_FILE"
    sed -i "s|media_gateway_ws_base=ws://voice-gateway.unifiedvoice.svc.cluster.local:8080|media_gateway_ws_base=ws://${MEDIA_GATEWAY_HOST}|" "$VARS_FILE"
  fi
fi

rm -f /usr/local/freeswitch/conf/sip_profiles/mrf.xml

LOCAL_IP=$(hostname -I 2>/dev/null | awk '{print $1}')
if [ -n "$LOCAL_IP" ] && [ -f "$VARS_FILE" ]; then
  sed -i "s|local_ip_v4=auto|local_ip_v4=${LOCAL_IP}|" "$VARS_FILE"
  sed -i "s|domain=\$\${local_ip_v4}|domain=${LOCAL_IP}|" "$VARS_FILE"
fi

freeswitch -nonat -nf "$@" &
FS_PID=$!

for i in $(seq 1 30); do
  if fs_cli -H 127.0.0.1 -P 8022 -x "status" >/dev/null 2>&1; then
    fs_cli -H 127.0.0.1 -P 8022 -x "sofia profile external start" >/dev/null 2>&1
    fs_cli -H 127.0.0.1 -P 8022 -x "sofia profile internal start" >/dev/null 2>&1
    echo "Sofia profiles started"
    break
  fi
  sleep 1
done

wait $FS_PID
