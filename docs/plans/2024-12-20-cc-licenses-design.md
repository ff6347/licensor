# Add Creative Commons Licenses

## Overview

Add the four CC 4.0 licenses missing from choosealicense.com by fetching them
directly from creativecommons.org.

## Licenses to Add

| Key | Name | SPDX ID | Type |
|-----|------|---------|------|
| `cc-by-nd-4.0` | CC Attribution-NoDerivatives 4.0 | CC-BY-ND-4.0 | restrictive |
| `cc-by-nc-4.0` | CC Attribution-NonCommercial 4.0 | CC-BY-NC-4.0 | non-commercial |
| `cc-by-nc-sa-4.0` | CC Attribution-NonCommercial-ShareAlike 4.0 | CC-BY-NC-SA-4.0 | non-commercial |
| `cc-by-nc-nd-4.0` | CC Attribution-NonCommercial-NoDerivatives 4.0 | CC-BY-NC-ND-4.0 | non-commercial |

## Data Source

Plaintext endpoint: `https://creativecommons.org/licenses/{key}/4.0/legalcode.txt`

Examples:
- https://creativecommons.org/licenses/by-nc-sa/4.0/legalcode.txt
- https://creativecommons.org/licenses/by-nd/4.0/legalcode.txt

## Implementation Tasks

1. **Add CC license metadata** - Static list of the 4 CC licenses with name, SPDX ID, type
2. **Add CC license fetcher** - Function to fetch from creativecommons.org endpoint
3. **Integrate with getLicenseList()** - Include CC licenses in the combined list
4. **Integrate with getLicense()** - Route CC license keys to the CC fetcher
5. **Update cache** - CC licenses cached alongside GitHub licenses
6. **Add new license types** - `non-commercial` and `restrictive` types

## Type Classifications

- `permissive` - few restrictions (existing, e.g., MIT, Apache)
- `copyleft` - requires sharing under same license (existing, e.g., GPL)
- `non-commercial` - prohibits commercial use (new)
- `restrictive` - prohibits derivatives but allows commercial (new)

## Testing

- Test CC license metadata is correct
- Test fetching from creativecommons.org endpoint
- Test CC licenses appear in list output
- Test `licensor get cc-by-nc-sa-4.0` returns correct content
- Test caching works for CC licenses
