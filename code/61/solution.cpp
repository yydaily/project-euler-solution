#include <iostream>
#include <vector>

struct Candidate {
    int value;
    int bit;
};

struct Search {
    std::vector<Candidate> byPrefix[100];
    bool usedValue[10000]{};

    int extend(int prefix, int target, int remaining, int sum) {
        if (remaining == 0)
            return prefix == target ? sum : 0;

        for (auto [value, bit] : byPrefix[prefix]) {
            // A value such as 8128 can belong to more than one type.
            if (!(remaining & bit) || usedValue[value])
                continue;
            usedValue[value] = true;
            int result = extend(value % 100, target, remaining ^ bit, sum + value);
            usedValue[value] = false;
            if (result)
                return result;
        }
        return 0;
    }
};

int main() {
    Search search;
    std::vector<int> starts;
    for (int sides = 3; sides <= 8; ++sides) {
        for (int n = 1; ; ++n) {
            int value = n * ((sides - 2) * n - (sides - 4)) / 2;
            if (value >= 10000)
                break;
            if (value < 1000 || value % 100 < 10)
                continue;
            if (sides == 8)
                starts.push_back(value);
            else
                search.byPrefix[value / 100].push_back({value, 1 << (sides - 3)});
        }
    }

    // Rotate the cycle to start with its octagonal number.
    constexpr int remaining = (1 << 5) - 1; // Types 3 through 7.
    for (int start : starts) {
        search.usedValue[start] = true;
        int result = search.extend(start % 100, start / 100, remaining, start);
        search.usedValue[start] = false;
        if (result) {
            std::cout << result << '\n';
            return 0;
        }
    }
    return 1;
}
