#ifndef HOOK_PATCH_H
#define HOOK_PATCH_H

#include <cstdint>
#include <string>
#include <vector>

// A byte patch in the game's code or data. Values outside 0..0xFF in `expected` match any byte; in `patch` they leave
// the byte as it is.
struct Patch {
    uintptr_t address;
    std::vector<signed short> expected;
    std::vector<signed short> patch;
    std::string description;

    // Filled in by Write. Public so the patch tables can keep using designated initializers.
    std::vector<uint8_t> original{};

    // Whether memory holds the expected bytes. Reads only.
    bool Matches() const;

    // Checks the expected bytes again, saves the bytes it replaces and writes the patch.
    bool Write();

    // Puts back the bytes saved by Write.
    bool Restore() const;
};

#endif // HOOK_PATCH_H
