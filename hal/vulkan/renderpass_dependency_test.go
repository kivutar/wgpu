//go:build !(js && wasm)

package vulkan

import (
	"testing"

	"github.com/gogpu/wgpu/hal/vulkan/vk"
)

// A pass that loads what an earlier pass stored must wait for that write, for
// color (including MSAA resolves) and for depth/stencil.
func TestAttachmentDependencyCoversLoadAfterStore(t *testing.T) {
	dep := attachmentDependency()
	if dep.SrcSubpass != vk.SubpassExternal || dep.DstSubpass != 0 {
		t.Fatalf("subpasses = %d -> %d, want external -> 0", dep.SrcSubpass, dep.DstSubpass)
	}

	for _, tt := range []struct {
		name                  string
		storeStage, loadStage vk.PipelineStageFlagBits
		write, read           vk.AccessFlagBits
	}{
		{
			"color", vk.PipelineStageColorAttachmentOutputBit, vk.PipelineStageColorAttachmentOutputBit,
			vk.AccessColorAttachmentWriteBit, vk.AccessColorAttachmentReadBit,
		},
		{
			"depth/stencil", vk.PipelineStageLateFragmentTestsBit, vk.PipelineStageEarlyFragmentTestsBit,
			vk.AccessDepthStencilAttachmentWriteBit, vk.AccessDepthStencilAttachmentReadBit,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if dep.SrcStageMask&vk.PipelineStageFlags(tt.storeStage) == 0 || dep.SrcAccessMask&vk.AccessFlags(tt.write) == 0 {
				t.Errorf("source scope (stages %#x, access %#x) misses the store", dep.SrcStageMask, dep.SrcAccessMask)
			}
			if dep.DstStageMask&vk.PipelineStageFlags(tt.loadStage) == 0 || dep.DstAccessMask&vk.AccessFlags(tt.read) == 0 {
				t.Errorf("destination scope (stages %#x, access %#x) misses the load", dep.DstStageMask, dep.DstAccessMask)
			}
			// Clears and layout transitions write, so writes must wait too.
			if dep.DstAccessMask&vk.AccessFlags(tt.write) == 0 {
				t.Errorf("destination access %#x misses writes", dep.DstAccessMask)
			}
		})
	}
}
