#stage 1 


FROM node:22-alpine AS builder 

WORKDIR /app

COPY package*.json ./

RUN npm install --omit=dev

COPY server.js .

#stage 2 

FROM node:22-alpine 

WORKDIR /app

COPY --from=builder /app .

EXPOSE 3000

CMD ["node","server.js"]
