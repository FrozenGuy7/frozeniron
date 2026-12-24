#ifndef HOOK_SECONDINSTANCE_H
#define HOOK_SECONDINSTANCE_H

namespace Dynamite {
    // Test-only, see InstanceName.h. Call from the hook constructor after Install(): it shares MinHook
    // with the game hooks, and must run before the game creates its mutex.
    void SetupSecondInstance();
} // namespace Dynamite

#endif // HOOK_SECONDINSTANCE_H
