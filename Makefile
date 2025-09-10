ZIPDIR := artifacts
CURATOR := $(ZIPDIR)/nflverse-curator.zip
MATERIALIZER := $(ZIPDIR)/athena-materializer.zip

.PHONY: all clean zip-curator zip-materializer
all: zip-curator zip-materializer

$(ZIPDIR):
	mkdir -p $(ZIPDIR)

zip-curator: $(ZIPDIR)
	cd tools/nflverse-curator && GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o ../../bootstrap
	cd tools/nflverse-curator && zip -j ../../$(CURATOR) ../../bootstrap && rm -f ../../bootstrap

zip-materializer: $(ZIPDIR)
	cd tools/athena-materializer && GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o ../../bootstrap
	cd tools/athena-materializer && zip -j ../../$(MATERIALIZER) ../../bootstrap && rm -f ../../bootstrap

clean:
	rm -rf $(ZIPDIR) bootstrap