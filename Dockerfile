FROM ubuntu:latest
LABEL authors="desgr"

ENTRYPOINT ["top", "-b"]