// Host-side test for PacketWindow: which packet numbers RecvRaw accepts.
#include "PacketWindow.h"

#include <cstdio>

static int failures = 0;

static void Expect(const bool ok, const char *what) {
    if (!ok) {
        std::printf("FAIL: %s\n", what);
        failures++;
    }
}

int main() {
    using Dynamite::PacketWindow;
    PacketWindow w;

    Expect(!w.IsUnseen(0), "packet 0 is never valid");
    Expect(w.IsUnseen(1) && w.IsNewest(1), "first packet");
    w.Mark(1);
    Expect(!w.IsUnseen(1), "duplicate of the newest packet");
    Expect(w.Highest() == 1, "highest after the first packet");

    // 2 and 3 overtaken by 5: both still accepted once, but not as newest
    w.Mark(5);
    Expect(w.IsUnseen(3) && !w.IsNewest(3), "late packet inside the window");
    w.Mark(3);
    Expect(!w.IsUnseen(3), "duplicate of a late packet");
    Expect(w.IsUnseen(2) && w.IsUnseen(4), "other late packets");
    Expect(!w.IsUnseen(5), "duplicate of the highest packet");
    Expect(!w.IsUnseen(1), "a packet seen before a newer one stays seen");
    Expect(w.Highest() == 5, "a late packet doesn't move the highest");

    // window edge: age 63 is tracked, age 64 is too old
    w.Mark(100);
    Expect(w.IsUnseen(37), "age 63 is inside the window");
    Expect(!w.IsUnseen(36), "age 64 is too old");
    w.Mark(37);
    Expect(!w.IsUnseen(37), "age 63 after marking");

    // a jump past the window forgets everything older
    w.Mark(1000);
    Expect(w.IsUnseen(999), "packet just below a big jump");
    Expect(!w.IsUnseen(100), "packet before a big jump is too old");
    Expect(!w.IsUnseen(1000), "duplicate after a big jump");

    // marking 0 changes nothing
    w.Mark(0);
    Expect(w.Highest() == 1000, "Mark(0) is ignored");

    w.Reset();
    Expect(w.Highest() == 0 && w.IsUnseen(1), "reset starts over");

    std::printf("%s: %d failure(s)\n", failures == 0 ? "OK" : "FAILED", failures);
    return failures == 0 ? 0 : 1;
}
