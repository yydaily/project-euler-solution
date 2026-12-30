#include <algorithm>
#include <bitset>
#include <cstdint>
#include <iostream>
#include <string>
#include <vector>

std::string period() {
    constexpr long long seed = 14025256;
    long long value = seed;
    std::string digits;
    do {
        digits += std::to_string(value);
        value = value * value % 20300713;
    } while (value != seed);
    return digits;
}

long long solve(long long limit) {
    auto digits = period();
    int size = 0;
    for (char c : digits) size += c - '0';

    // Bit k-1 marks a positive prefix sum k. Pad with one zero word.
    using Word = std::uint64_t;
    std::vector<Word> ends((size + 63) / 64 + 1);
    int end = -1;
    for (char c : digits) {
        end += c - '0';
        ends[end / 64] |= Word{1} << (end % 64);
    }

    long long full = limit / size, total = 0;
    int tail = limit % size;
    for (int first = 0; first < size;) {
        // Keep all targets in this block at the same multiplicity.
        int width = std::min(64, (first < tail ? tail : size) - first);
        long long copies = full + (first < tail);
        Word remaining = ~Word{0} >> (64 - width);
        int target = first;
        for (std::size_t i = 0; i < digits.size() && remaining; ++i) {
            // Read 64 consecutive bits, wrapping at the digit sum of the period.
            int j = target / 64, shift = target % 64;
            Word window = ends[j] >> shift;
            if (shift) window |= ends[j + 1] << (64 - shift);
            if (size - target < width) window |= ends[0] << (size - target);
            Word reached = remaining & window;
            remaining ^= reached;
            total += copies * (i + 1) * std::bitset<64>(reached).count();
            target += digits[i] - '0';
            if (target >= size) target -= size;
        }
        first += width;
    }
    return total;
}

int main() {
    std::cout << solve(2'000'000'000'000'000LL) << '\n';
}
