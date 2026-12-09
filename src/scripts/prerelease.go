package main

func Prerelease() {
	BundleWeb()
	RunBash("src/scripts/build-docker.sh")
	RunBash("src/scripts/build-dist.sh")
}
