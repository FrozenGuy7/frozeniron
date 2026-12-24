#include "patch.h"
#include "windows.h"

namespace {
    bool WriteBytes(const uintptr_t address, const std::vector<uint8_t> &bytes, const std::vector<bool> &mask) {
        DWORD oldProtect;
        if (!VirtualProtect(reinterpret_cast<LPVOID>(address), bytes.size(), PAGE_EXECUTE_READWRITE, &oldProtect)) {
            return false;
        }

        for (size_t i = 0; i < bytes.size(); ++i) {
            if (mask[i]) {
                *reinterpret_cast<uint8_t *>(address + i) = bytes[i];
            }
        }

        DWORD unused;
        const auto restored = VirtualProtect(reinterpret_cast<LPVOID>(address), bytes.size(), oldProtect, &unused);
        FlushInstructionCache(GetCurrentProcess(), reinterpret_cast<LPCVOID>(address), bytes.size());
        return restored;
    }
} // namespace

bool Patch::Matches() const {
    for (size_t i = 0; i < expected.size(); ++i) {
        const auto want = expected[i];
        if (want < 0 || want > 0xFF) {
            continue;
        }

        if (*reinterpret_cast<const uint8_t *>(address + i) != static_cast<uint8_t>(want)) {
            return false;
        }
    }

    return true;
}

bool Patch::Write() {
    if (!Matches()) {
        return false;
    }

    original.assign(reinterpret_cast<const uint8_t *>(address), reinterpret_cast<const uint8_t *>(address) + patch.size());

    std::vector<uint8_t> bytes(patch.size());
    std::vector<bool> mask(patch.size());
    for (size_t i = 0; i < patch.size(); ++i) {
        mask[i] = patch[i] >= 0 && patch[i] <= 0xFF;
        bytes[i] = mask[i] ? static_cast<uint8_t>(patch[i]) : 0;
    }

    return WriteBytes(address, bytes, mask);
}

bool Patch::Restore() const {
    if (original.empty()) {
        return true;
    }

    return WriteBytes(address, original, std::vector<bool>(original.size(), true));
}
