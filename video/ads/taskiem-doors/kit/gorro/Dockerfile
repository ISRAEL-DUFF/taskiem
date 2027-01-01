FROM node:22-alpine
WORKDIR /kit
COPY *.mjs cast.json ./
RUN mkdir data && chown node data
USER node
ENV PORT=8080
EXPOSE 8080
CMD ["node", "server.mjs"]
