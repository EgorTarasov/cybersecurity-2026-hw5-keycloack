FROM quay.io/keycloak/keycloak:26.8.2

COPY --chmod=755 healthcheck.sh /opt/keycloak/healthcheck.sh
COPY realm-app.json /opt/keycloak/data/import/realm-app.json
