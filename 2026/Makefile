# Low-overhead shortcuts. DAY is zero-padded to match the directory name.
# Usage:
#   make run DAY=01 PART=1 INPUT=sample.txt
#   make run DAY=01 PART=2                 # defaults to input.txt
#   make new DAY=02                        # scaffold a new day from day01's template

.PHONY: run new

PART  ?= 1
INPUT ?= input.txt

run:
	cd day$(DAY) && go run . -part=$(PART) -input=$(INPUT)

new:
	mkdir -p day$(DAY)
	cp day01/main.go day$(DAY)/main.go
	touch day$(DAY)/input.txt day$(DAY)/sample.txt
	@echo "Created day$(DAY)/ — now replace part1/part2 in main.go and paste your inputs."