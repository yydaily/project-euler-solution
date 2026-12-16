#include <algorithm>
#include <iostream>
#include <unordered_map>

struct Group {
    long long first = 0;
    int count = 0;
};

long long signature(long long value) {
    // Each digit has a five-bit counter, enough for any 64-bit integer.
    long long key = 0;
    while (value > 0) {
        key += 1LL << (5 * (value % 10));
        value /= 10;
    }
    return key;
}

int main() {
    constexpr int target = 5;
    long long n = 1;
    for (long long limit = 10; ; limit *= 10) {
        std::unordered_map<long long, Group> groups;
        for (; n * n * n < limit; ++n) {
            long long cube = n * n * n;
            auto& group = groups[signature(cube)];
            if (group.count == 0)
                group.first = cube;
            ++group.count;
        }

        // Only a complete digit length gives the final size of each group.
        long long best = limit;
        for (const auto& [key, group] : groups) {
            if (group.count == target)
                best = std::min(best, group.first);
        }
        if (best < limit) {
            std::cout << best << '\n';
            return 0;
        }
    }
}
