param(
    [Parameter(Mandatory = $true)][string]$Profile,
    [Parameter(Mandatory = $true)][string]$Inventory,
    [Parameter(Mandatory = $true)][string]$Metadata,
    [string]$Tags = "",
    [string]$CoverPkg = "",
    [Parameter(Mandatory = $true)][string[]]$Package
)

$packageArgs = @()
foreach ($spec in $Package) { $packageArgs += @("-package", $spec) }
& go -C backend run ./internal/coveragegate -write-metadata $Metadata -inventory $Inventory -tags $Tags -coverpkg $CoverPkg @packageArgs
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
& go -C backend run ./internal/coveragegate -profile $Profile -inventory $Inventory -metadata $Metadata -tags $Tags -coverpkg $CoverPkg -threshold 85 @packageArgs
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
