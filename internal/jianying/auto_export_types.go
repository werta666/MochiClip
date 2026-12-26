package jianying

// AutoExportRequest configures automated Jianying Pro GUI export via Win32 + native Windows OCR.
type AutoExportRequest struct {
	DraftName   string `json:"draftName"`
	DraftPath   string `json:"draftPath,omitempty"`
	OutputDir   string `json:"outputDir,omitempty"`
	OutputName  string `json:"outputName,omitempty"`
	JianyingExe string `json:"jianyingExe,omitempty"`
	FFprobePath string `json:"ffprobePath,omitempty"`
	TimeoutSec  int    `json:"timeoutSec,omitempty"`
	ReturnHome  bool   `json:"returnHome"`
	DryRun      bool   `json:"dryRun,omitempty"` // stop right after opening export modal (do not click confirm)
	DebugDir    string `json:"debugDir,omitempty"`
}

// AutoExportResult describes the outcome of an automated Jianying Pro MP4 export.
type AutoExportResult struct {
	DraftName   string   `json:"draftName"`
	OutputPath  string   `json:"outputPath"`
	ExportDir   string   `json:"exportDir,omitempty"`
	DurationSec float64  `json:"durationSec"`
	FileSize    int64    `json:"fileSize"`
	ElapsedSec  float64  `json:"elapsedSec"`
	DryRun      bool     `json:"dryRun,omitempty"`
	Steps       []string `json:"steps"`
}
