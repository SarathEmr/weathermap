FROM node:22-alpine AS build

WORKDIR /app
ARG APP_PORT=3000
ENV APP_PORT=$APP_PORT
COPY package.json ./
RUN npm install
COPY . ./
RUN npm run build

FROM nginx:alpine
COPY --from=build /app/dist /usr/share/nginx/html
EXPOSE 80
