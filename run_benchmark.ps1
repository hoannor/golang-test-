$ErrorActionPreference = "Stop"

$versions = @(
    "v1_goSortDefault",
    "v2_FindTopNByForN",
    "v3_parallel"
)

New-Item -ItemType Directory -Force -Path "benchmark_results" | Out-Null

foreach ($version in $versions) {
    Write-Host "Running benchmark: $version" -ForegroundColor Cyan

    go test "./$version" `
        -run '^$' `
        -bench '^BenchmarkProcessor' `
        -benchmem `
        -benchtime=3s `
        -count=10 `
    | Tee-Object -FilePath "benchmark_results/$version.txt"
}