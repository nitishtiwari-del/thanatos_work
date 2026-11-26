FROM rust:1-slim

COPY . /src
WORKDIR /src
RUN cargo build --release && mv target/release/sqlfmt /usr/local/bin/sqlfmt

RUN mkdir /work
WORKDIR /work

CMD ["sqlfmt", "."]
