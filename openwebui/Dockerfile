FROM ghcr.io/open-webui/open-webui:v0.14.1-slim
COPY integration.py patch.py /app/backend/
RUN cd /app/backend && python patch.py
