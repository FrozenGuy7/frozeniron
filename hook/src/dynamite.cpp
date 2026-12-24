#include "dynamite.h"
#include "windows.h"
#include <algorithm>
#include <csignal>
#include <eh.h>
#include <exception>
#include <filesystem>
#include <fstream>
#include <iostream>
#include <vector>

#include "Config.h"
#include "Messagebox.h"
#include "MinHook.h"
#include "Tpp/TppGameObject.h"
#include "Tpp/TppNPCLifeState.h"
#include "memtag.h"
#include "mgsvtpp_addresses_1_0_15_3_en.h"
#include "mgsvtpp_addresses_1_0_15_4_en.h"
#include "mgsvtpp_func_typedefs.h"
#include "patch.h"
#include "spdlog/fmt/fmt.h"
#include "spdlog/sinks/basic_file_sink.h"
#include "spdlog/spdlog.h"
#include "util.h"

#include "DynamiteHook.h"
#include "DynamiteLua.h"
#include "SecondInstance.h"

namespace Dynamite {
    namespace {
        struct KnownBuild {
            uint32_t timestamp;
            // FNV-1a 64 of the first SizeOfHeaders bytes of the exe file: DOS, PE and section headers.
            uint64_t headerHash;
            GameVersion version;
        };

        constexpr KnownBuild knownBuilds[] = {
            {1613108497, 0xbd8cfb498a8d5bf7, GameVersion::V1_0_15_3},
            {1783412888, 0x577caf2dd9985325, GameVersion::V1_0_15_4},
        };

        uint64_t Fnv1a64(const uint8_t *data, const size_t size) {
            uint64_t hash = 0xcbf29ce484222325;
            for (size_t i = 0; i < size; ++i) {
                hash ^= data[i];
                hash *= 0x100000001b3;
            }

            return hash;
        }

        // Reads the headers from the file, not from memory, so the result doesn't depend on what the loader changed.
        bool HashExeHeaders(HMODULE exe, const size_t size, uint64_t *hash) {
            WCHAR path[MAX_PATH]{0};
            if (GetModuleFileNameW(exe, path, MAX_PATH) == 0) {
                return false;
            }

            std::ifstream file(std::filesystem::path(path), std::ios::binary);
            std::vector<uint8_t> headers(size);
            if (!file.read(reinterpret_cast<char *>(headers.data()), static_cast<std::streamsize>(size))) {
                return false;
            }

            *hash = Fnv1a64(headers.data(), headers.size());
            return true;
        }
    } // namespace

    GameVersion DetectGameVersion(HMODULE exe) {
        const auto base = reinterpret_cast<const uint8_t *>(exe);
        const auto dos = reinterpret_cast<const IMAGE_DOS_HEADER *>(base);
        if (dos->e_magic != IMAGE_DOS_SIGNATURE) {
            return GameVersion::Unknown;
        }

        const auto nt = reinterpret_cast<const IMAGE_NT_HEADERS64 *>(base + dos->e_lfanew);
        if (nt->Signature != IMAGE_NT_SIGNATURE) {
            return GameVersion::Unknown;
        }

        const auto timestamp = nt->FileHeader.TimeDateStamp;
        const KnownBuild *build = nullptr;
        for (const auto &b : knownBuilds) {
            if (b.timestamp == timestamp) {
                build = &b;
            }
        }

        if (build == nullptr) {
            spdlog::error("unknown game exe, PE timestamp {}", timestamp);
            return GameVersion::Unknown;
        }

        const size_t headerSize = nt->OptionalHeader.SizeOfHeaders;
        uint64_t hash = 0;
        if (headerSize == 0 || headerSize > 0x10000 || !HashExeHeaders(exe, headerSize, &hash)) {
            // Not evidence of a modified exe; the patch checks still guard every write.
            spdlog::warn("cannot read the exe headers, skipping the header check");
            return build->version;
        }

        if (hash != build->headerHash) {
            spdlog::error("game exe has the PE timestamp of {} but different headers (hash {:#x}, expected {:#x}): modified or repacked exe",
                GameVersionName(build->version),
                hash,
                build->headerHash);
            return GameVersion::Unknown;
        }

        return build->version;
    }

    const char *GameVersionName(const GameVersion v) {
        switch (v) {
        case GameVersion::V1_0_15_3:
            return "1.0.15.3";
        case GameVersion::V1_0_15_4:
            return "1.0.15.4";
        default:
            return "unknown";
        }
    }

    void Dynamite::AbortHandler(int signal_number) {
        auto l = spdlog::get(logName);
        if (l != nullptr) {
            l->error("abort was called");
            l->flush();
        }
    }

    void TerminateHandler() {
        const auto l = spdlog::get(logName);
        if (l != nullptr) {
            l->error("terminate was called");
            l->flush();
        }

        terminate_Original();
    }

    LONG WINAPI Dynamite::UnhandledExceptionHandler(EXCEPTION_POINTERS * /*ExceptionInfo*/) {
        const auto log = spdlog::get(logName);
        if (log != nullptr) {
            log->error("Unhandled exception");
            log->flush();
        }

        // return g_showCrashDialog ? EXCEPTION_CONTINUE_SEARCH : EXCEPTION_EXECUTE_HANDLER;
        return EXCEPTION_CONTINUE_SEARCH;
    }

    bool Dynamite::ReadConfig() {
        ConfigValidateResult r{};
        if (!cfg.Read(&r)) {
            Disable("Config error in dynamite\\dynamite.ini: " + r.Message);
            return false;
        }

        cfg.Log();
        return true;
    }

    void Dynamite::Disable(const std::string &reason) {
        disabled = true;
        spdlog::error("frozeniron is disabled: {}", reason);

        const auto message = reason + "\n\nCo-op is off for this session; the game continues without it.\n"
                                      "Details are in dynamite\\dynamite.log.txt.";
        ShowMessageBox(message.c_str(), "frozeniron is disabled", MB_ICONWARNING);
    }

    bool Dynamite::InsideImage(const uintptr_t address, const size_t size) const {
        const auto base = reinterpret_cast<const uint8_t *>(RealBaseAddr);
        const auto dos = reinterpret_cast<const IMAGE_DOS_HEADER *>(base);
        const auto nt = reinterpret_cast<const IMAGE_NT_HEADERS64 *>(base + dos->e_lfanew);
        const uintptr_t end = RealBaseAddr + nt->OptionalHeader.SizeOfImage;
        return address >= RealBaseAddr && size <= end - address;
    }

    bool Dynamite::Install() {
        auto patches = GetPatches();

        Patch url{};
        std::string urlError;
        if (!MasterServerURLPatch(cfg.MasterServerURL, &url, &urlError)) {
            Disable(urlError);
            return false;
        }
        patches.push_back(url);

        // Check everything before changing anything: a mismatch means this exe isn't the build the tables describe.
        for (const auto &p : patches) {
            const auto size = std::max(p.expected.size(), p.patch.size());
            if (!InsideImage(p.address, size) || !p.Matches()) {
                spdlog::error("patch check failed at {:#x}: {}", p.address, p.description);
                Disable(fmt::format("The game's code at {:#x} isn't what frozeniron expects, so this exe may be modified.", p.address));
                return false;
            }
        }
        spdlog::info("{} patch sites checked", patches.size());

        if (const auto status = MH_Initialize(); status != MH_OK) {
            Disable(fmt::format("The hook library failed to start: {}.", MH_StatusToString(status)));
            return false;
        }

        if (!CreateHooks()) {
            MH_Uninitialize();
            Disable("A hook couldn't be installed.");
            return false;
        }

        for (size_t i = 0; i < patches.size(); ++i) {
            if (patches[i].Write()) {
                continue;
            }

            spdlog::error("patch write failed at {:#x}: {}", patches[i].address, patches[i].description);
            for (size_t j = 0; j < i; ++j) {
                if (!patches[j].Restore()) {
                    spdlog::error("cannot restore the bytes at {:#x}", patches[j].address);
                }
            }

            MH_Uninitialize();
            Disable(fmt::format("Writing the patch at {:#x} failed.", patches[i].address));
            return false;
        }

        return true;
    }

    void Dynamite::RebaseAddresses() {
        for (const auto &[name, addr] : addressSet) {
            const uint64_t rebasedAddr = (addr - BaseAddr) + RealBaseAddr;
            addressSet[name] = rebasedAddr;
        }
    }

    void Dynamite::SetupLogger() {
        log = spdlog::basic_logger_st(logName, logPath.string(), true);
        spdlog::set_default_logger(log);
        // using `flush_every` with multithreaded logger will result in application hang during DLL_PROCESS_DETACH
        spdlog::flush_on(spdlog::level::info);
        log->info("starting");
        log->info("frozeniron {}", SOFTWARE_VERSION);
    }

    Dynamite::Dynamite() : thisModule{GetModuleHandle(nullptr)} {
        signal(SIGABRT, &AbortHandler);
        terminate_Original = std::set_terminate(TerminateHandler);
        _set_abort_behavior(1, _WRITE_ABORT_MSG);
        SetUnhandledExceptionFilter(UnhandledExceptionHandler);

        SetupLogger();

        // mgo bad
        HMODULE hExe = GetModuleHandle(nullptr);
        WCHAR fullPath[MAX_PATH]{0};
        GetModuleFileNameW(hExe, fullPath, MAX_PATH);
        std::filesystem::path path(fullPath);
        std::wstring exeName = path.filename().c_str();
        if (exeName.find(L"mgo") != std::wstring::npos) {
            return;
        }

        gameVersion = DetectGameVersion(hExe);
        log->info("game version {}", GameVersionName(gameVersion));
        switch (gameVersion) {
        case GameVersion::V1_0_15_3:
            addressSet = mgsvtpp_adresses_1_0_15_3_en;
            break;
        case GameVersion::V1_0_15_4:
            addressSet = mgsvtpp_adresses_1_0_15_4_en;
            break;
        default:
            Disable("This game exe isn't a version frozeniron supports, or it was modified.\n"
                    "Supported versions: 1.0.15.3 and 1.0.15.4 (Steam, unmodified).");
            return;
        }

        RealBaseAddr = (size_t)GetModuleHandle(nullptr);

        RebaseAddresses();
        SetFuncPtrs();
        if (!ReadConfig() || !Install()) {
            return;
        }

        // after Install, so a disabled hook changes nothing; the game creates its mutex about 1 s after start
        SetupSecondInstance();

        dynamiteCore.WithConfig(&cfg);
        log->info("hooks and patches installed");
    }

    Dynamite::~Dynamite() {
        MH_Uninitialize();
    }


}