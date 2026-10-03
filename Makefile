###################
# subject	ISA
# task		proj
# author 	Roman Pružinský
# xlogin 	xpruzir00
# faculty	VUT-FIT
###################

TARGET=isa-proj
XLOGIN=xpruzir00

SRC_DIR = src

.PHONY: all c clean run zip zipp test NixDevShellName shell

######################################
############## defauls ###############

all: $(TARGET)

NixDevShellName:
	@echo go

shell:
	nix develop ../dev-envs#go

############## defauls ###############
######################################
################ run #################

run:
	go run ./$(SRC_DIR)

################ run #################
######################################
################ libs ################

$(TARGET):
	go build -o $(TARGET) ./$(SRC_DIR)

################ libs ################
######################################
################ test ################

test:
	go vet ./$(SRC_DIR)/...
	go test -count=1 ./$(SRC_DIR)/...

################ test ################
######################################
################ misc ################

c: clean
clean:
	rm -rf $(TARGET) $(XLOGIN).zip

zip: clean
	zip -r $(XLOGIN).zip $(SRC_DIR)/ go.mod go.sum Makefile LICENSE README.md CHANGELOG.md

################ misc ################
######################################

# nix develop ../dev-envs#go

zipp:
	rm -f $(XLOGIN)_zipp.zip
	zip -r $(XLOGIN)_zipp.zip . -x "ipk*" "goDemo/*" "dev-envs/*" ".direnv/*" ".git/*" CLAUDE.md
	cp $(XLOGIN)_zipp.zip ~/Downloads/
