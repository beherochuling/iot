FROM alpine:3.14

ENV WORKDIR /data

ADD ./main   $WORKDIR/main
RUN chmod +x $WORKDIR/main

WORKDIR $WORKDIR

EXPOSE 9403
CMD ./main
