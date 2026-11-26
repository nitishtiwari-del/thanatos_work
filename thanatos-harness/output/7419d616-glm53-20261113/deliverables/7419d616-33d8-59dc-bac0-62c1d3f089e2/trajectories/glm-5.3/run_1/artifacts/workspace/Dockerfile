FROM python:3.12-alpine3.20
LABEL maintainer="Pythontr.Com Huseyin OZDEMIR"

ENV PYTHONUNBUFFERED=1

COPY ./requirements.txt /tmp/requirements.txt
COPY ./requirements.dev.txt /tmp/requirements.dev.txt
COPY . /app
WORKDIR /app
EXPOSE 8000
ARG DEV=false
RUN apk update
RUN apk add --update --no-cache postgresql-client jpeg-dev && \
    apk add --update --no-cache --virtual .tmp-build-deps \
    gcc libc-dev linux-headers postgresql-dev musl-dev zlib zlib-dev
RUN python -m venv /venv && \
    /venv/bin/pip install --upgrade pip && \
    /venv/bin/pip install -r /tmp/requirements.txt && \
    if [ $DEV = "true" ]; \
        then /venv/bin/pip install -r /tmp/requirements.dev.txt ; \
    fi && \
    rm -rf /var/cache/apk/* && \
    rm -rf /tmp/* && \
    adduser \
        --disabled-password \
        -D \
        user

RUN apk del .tmp-build-deps
ENV PATH="/venv/bin:$PATH"

USER user

CMD ["gunicorn", "-b", "0.0.0.0:8000", \
     "-k", "uvicorn.workers.UvicornWorker", "app.main:app"]
