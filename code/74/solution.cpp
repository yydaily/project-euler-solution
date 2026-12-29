#include <array>
#include <iostream>
#include <unordered_map>

constexpr std::array<int, 10> factorial = {1, 1, 2, 6, 24, 120, 720, 5040, 40320, 362880};

int chainLength(int value) {
    // Seed every member of the three nontrivial cycles given in the problem.
    static std::unordered_map<int, int> lengths{
        {169, 3}, {363601, 3}, {1454, 3},
        {871, 2}, {45361, 2}, {872, 2}, {45362, 2}
    };
    auto it = lengths.find(value);
    if (it != lengths.end())
        return it->second;

    int sum = 0;
    for (int n = value; n; n /= 10)
        sum += factorial[n % 10];
    int length = sum == value ? 1 : 1 + chainLength(sum);
    lengths[value] = length;
    return length;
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
