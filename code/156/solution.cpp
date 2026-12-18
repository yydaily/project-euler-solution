#include <iostream>

using i64 = long long;

// 'hits' counts the target digit in the common prefix of this block.
i64 search(int digit, i64 start, i64 size, int places, int hits, i64 before) {
    if (size == 1) return before + hits == start ? start : 0;

    i64 width = size / 10;
    i64 suffix_hits = (places - 1) * (width / 10);
    i64 total = 0;
    for (int next = 0; next < 10; ++next) {
        int count = hits + (next == digit);
        i64 after = before + count * width + suffix_hits;
        // The cumulative count is nondecreasing throughout the block.
        if (before < start + width && after >= start) {
            total += search(digit, start, width, places - 1, count, before);
        }
        start += width;
        before = after;
    }
    return total;
}

int main() {
    i64 total = 0;
    for (int d = 1; d <= 9; ++d) {
        total += search(d, 0, 100000000000LL, 11, 0, 0);
    }
    std::cout << total << '\n';
}
