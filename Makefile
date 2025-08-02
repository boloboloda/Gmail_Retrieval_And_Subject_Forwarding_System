swagger:
	scripts/swagger.sh

tidy:
	scripts/tidy.sh

pre_commit: tidy swagger 
