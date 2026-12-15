package conf

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRuntimeApprovalsSurviveReload(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "state", "approvals.json")
	oldTools, oldFile := ToolsConfInfo, RuntimeBoundaryFileOverride
	ToolsConfInfo = &ToolsConf{AllowedCommands: " echo, pwd ", FileRootPath: &root}
	RuntimeBoundaryFileOverride = path
	ResetRuntimeBoundaryForTest()
	t.Cleanup(func() {
		ToolsConfInfo, RuntimeBoundaryFileOverride = oldTools, oldFile
		ResetRuntimeBoundaryForTest()
	})

	require.True(t, IsCommandAllowed("/bin/echo"))
	require.False(t, IsCommandAllowed("echo-more"))
	require.False(t, IsCommandAllowed("report"))
	extra := filepath.Join(t.TempDir(), "reports")
	for range 2 {
		AddAllowedCommand("/opt/bin/report")
		AddAllowedPathRoot(" " + extra + " ")
	}
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	var persisted struct{ Commands, Paths []string }
	require.NoError(t, json.Unmarshal(data, &persisted))
	require.Equal(t, []string{"report"}, persisted.Commands)
	require.Equal(t, []string{extra}, persisted.Paths)

	ResetRuntimeBoundaryForTest()
	require.True(t, IsCommandAllowed("report"))
	require.True(t, IsCommandAllowed("pwd"))
	require.False(t, IsCommandAllowed("unknown"))
	roots := AllowedPathRoots()
	require.Equal(t, []string{root, extra}, roots)
	roots[1] = "unapproved"
	require.Equal(t, []string{root, extra}, AllowedPathRoots())
}

func TestDomainEnvironmentOverrides(t *testing.T) {
	llm, audio, video, rag, register := LLMConfInfo, AudioConfInfo, VideoConfInfo, RagConfInfo, RegisterConfInfo
	t.Cleanup(func() {
		LLMConfInfo, AudioConfInfo, VideoConfInfo, RagConfInfo, RegisterConfInfo = llm, audio, video, rag, register
	})
	LLMConfInfo = &LLMConf{Stop: []string{"saved"}, Temperature: 0.75}
	AudioConfInfo = &AudioConf{TTSType: "saved"}
	VideoConfInfo = &VideoConf{Watermark: true}
	RagConfInfo = &RagConf{ChunkSize: 500}
	RegisterConfInfo = new(RegisterConf)
	for key, value := range map[string]string{
		"STOP": "first,,second,", "TEMPERATURE": "", "TOP_P": "0.85", "LOG_PROBS": "1", "MAX_TOKENS": "4096",
		"TTS_TYPE": "", "VOL_END_SMOOTH_WINDOW": "240", "GEMINI_VOICE_NAME": "voice",
		"WATERMARK": "false", "DURATION": "10", "FPS": "24",
		"QDRANT_PORT": "6334", "QDRANT_USE_TLS": "true", "CHUNK_SIZE": "", "CHUNK_OVERLAP": "50",
		"REGISTER_TYPE": "", "ETCD_URLS": "node1,node2",
	} {
		t.Setenv(key, value)
	}
	EnvLLMConf()
	EnvLLMConf()
	require.Equal(t, []string{"first", "second"}, LLMConfInfo.Stop)
	require.Equal(t, 0.75, LLMConfInfo.Temperature)
	require.Equal(t, 0.85, LLMConfInfo.TopP)
	require.True(t, LLMConfInfo.LogProbs)
	require.Equal(t, 4096, LLMConfInfo.MaxTokens)
	EnvAudioConf()
	require.Equal(t, "saved", AudioConfInfo.TTSType)
	require.Equal(t, 240, AudioConfInfo.VolEndSmoothWindow)
	require.Equal(t, "voice", AudioConfInfo.GeminiVoiceName)
	EnvVideoConf()
	require.False(t, VideoConfInfo.Watermark)
	require.Equal(t, 10, VideoConfInfo.Duration)
	require.Equal(t, 24, VideoConfInfo.FPS)
	EnvRagConf()
	require.Equal(t, 6334, RagConfInfo.QdrantPort)
	require.True(t, RagConfInfo.QdrantUseTLS)
	require.Equal(t, 500, RagConfInfo.ChunkSize)
	require.Equal(t, 50, RagConfInfo.ChunkOverlap)
	EnvRegisterConf()
	require.Equal(t, []string{"node1", "node2"}, RegisterConfInfo.EtcdURLs)
}
