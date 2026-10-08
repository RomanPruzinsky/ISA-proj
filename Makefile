###################
# subject	ISA
# task		project
# author 	Roman Pružinský
# xlogin 	xpruzir00
# faculty	VUT-FIT
###################

TARGET=isa-dnsproxy
XLOGIN=xpruzir00

SRC_DIR = src

.PHONY: all $(TARGET) c clean run zip zipp test NixDevShellName shell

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
	go run ./$(SRC_DIR) $(ARGS)

################ run #################
######################################
################ libs ################

$(TARGET):
	CGO_ENABLED=0 go build -trimpath -o $(TARGET) ./$(SRC_DIR)

################ libs ################
######################################
################ test ################

test: vet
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

vet:
	go vet ./$(SRC_DIR)/...

zipp:
	rm -f $(XLOGIN)_zipp.zip
	zip -r $(XLOGIN)_zipp.zip . -x "ipk*" "goDemo/*" "dev-envs/*" ".direnv/*" ".git/*" "$(TARGET)" "*.zip" CLAUDE.md
	cp $(XLOGIN)_zipp.zip ~/Downloads/
