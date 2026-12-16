#include <array>
#include <iostream>
#include <unordered_map>
#include <unordered_set>

constexpr std::array<int, 10> factorial = {1, 1, 2, 6, 24, 120, 720, 5040, 40320, 362880};

int chainLength(int value) {
    std::unordered_set<int> seen;
    while (seen.insert(value).second) {
        int sum = 0;
        for (; value; value /= 10)
            sum += factorial[value % 10];
        value = sum;
    }
    return static_cast<int>(seen.size());
}

int main() {
    // Group six-digit strings by their first factorial sum. Ignore leading zeros.
    std::unordered_map<int, int> ways{{0, 1}};
    for (int pos = 0; pos < 6; ++pos) {
        std::unordered_map<int, int> next;
        for (const auto& [sum, count] : ways) {
            for (int digit = 0; digit <= 9; ++digit) {
                int added = (sum == 0 && digit == 0) ? 0 : factorial[digit];
                next[sum + added] += count;
            }
        }
        ways.swap(next);
    }

    // The only cycles have length at most 3, so a 60-term chain starts off-cycle.
    int answer = 0;
    for (const auto& [sum, count] : ways)
        if (sum != 0 && chainLength(sum) == 59)
            answer += count;
    std::cout << answer << '\n';
}
