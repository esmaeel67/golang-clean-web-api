ARG ELASTIC_VERSION

# https://www.docker.elastic.co/
# FROM docker.elastic.co/elasticsearch/elasticsearch:${ELASTIC_VERSION:-9.4.0}

# Stage 1: Elasticsearch
FROM elastic/elasticsearch:${VERSION} AS elasticsearch

ENTRYPOINT ["/entrypoint.sh"]