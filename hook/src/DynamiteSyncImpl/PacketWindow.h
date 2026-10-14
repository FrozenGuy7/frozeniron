#ifndef HOOK_PACKETWINDOW_H
#define HOOK_PACKETWINDOW_H

#include <cstdint>

namespace Dynamite {
    // Tracks incoming dynamite packet numbers.
    // Steam P2P packets can be dropped or arrive out of order; a single "highest packet seen" counter
    // discards every packet that is overtaken by a newer one (for example, a burst of enemy markers).
    // This window remembers the last 64 packet numbers, so late packets can still be accepted once
    // while duplicates and very old packets are rejected.
    class PacketWindow {
      public:
        static constexpr uint32_t Size = 64;

        void Reset() {
            highest = 0;
            seen = 0;
        }

        uint32_t Highest() const { return highest; }

        // true if packet is newer than any packet seen before
        bool IsNewest(const uint32_t packetNumber) const { return packetNumber > highest; }

        // true if packet was not seen before and is not too old to be tracked
        bool IsUnseen(const uint32_t packetNumber) const {
            // packet numbers start with 1
            if (packetNumber == 0) {
                return false;
            }

            if (IsNewest(packetNumber)) {
                return true;
            }

            const auto age = highest - packetNumber;
            if (age >= Size) {
                return false;
            }

            return (seen & (1ULL << age)) == 0;
        }

        void Mark(const uint32_t packetNumber) {
            if (packetNumber == 0) {
                return;
            }

            if (IsNewest(packetNumber)) {
                const auto shift = packetNumber - highest;
                seen = shift >= Size ? 0 : seen << shift;
                seen |= 1;
                highest = packetNumber;
                return;
            }

            const auto age = highest - packetNumber;
            if (age < Size) {
                seen |= 1ULL << age;
            }
        }

      private:
        uint32_t highest = 0;
        // bit N is set if packet (highest - N) was seen
        uint64_t seen = 0;
    };
}

#endif // HOOK_PACKETWINDOW_H
