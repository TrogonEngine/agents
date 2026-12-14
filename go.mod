module github.com/trogonengine/agents

go 1.27

toolchain go1.27.1

require (
	github.com/go-gl/mathgl v1.2.0
	github.com/trogonengine/core v0.0.0-20261213010916-26ec47ad9a0d
	github.com/trogonengine/editor v0.0.0-20261213023808-dc21b0b2b128
	github.com/trogonengine/playtest v0.1.0-alpha.2
	github.com/trogonengine/procedural v0.1.0-alpha.2
	github.com/trogonengine/render v0.0.0-20261213015112-2f7d738f8449
)

require (
	github.com/go-webgpu/goffi v0.6.8 // indirect
	github.com/go-webgpu/webgpu v0.6.0 // indirect
	github.com/gogpu/gpucontext v0.32.1 // indirect
	github.com/gogpu/gputypes v0.9.2 // indirect
	github.com/gogpu/naga v0.22.8 // indirect
	github.com/gogpu/wgpu v0.35.6 // indirect
	github.com/mlange-42/ark v0.8.3 // indirect
	github.com/qmuntal/gltf v0.29.0 // indirect
	github.com/trogonengine/assets v0.0.0-20261213031254-d59ef9b8f239 // indirect
	golang.org/x/sys v0.47.0 // indirect
)

// Use the TrogonEngine forks at these versions so workspace checkouts still take precedence.
replace (
	github.com/go-webgpu/goffi v0.6.8 => github.com/trogonengine/goffi v0.6.9-0.20261214042732-b20c249ebb35
	github.com/gogpu/naga v0.22.8 => github.com/trogonengine/shader v0.22.9-0.20261214023147-7d50e350bfcd
	github.com/gogpu/wgpu v0.35.6 => github.com/trogonengine/gpu v0.0.0-20261214042956-d54f58316b9b
)
