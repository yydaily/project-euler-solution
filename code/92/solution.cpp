#include <iostream>
#include <vector>

bool reaches_89(int value) {
    while (value != 1 && value != 89) {
        int sum = 0;
        while (value > 0) {
            int digit = value % 10;
            sum += digit * digit;
            value /= 10;
        }
        value = sum;
    }
    return value == 89;
}

int main() {
    constexpr int digits = 7;
    // Leading zeros contribute nothing, so every start has one representation.
    std::vector<int> ways{1};
    for (int i = 0; i < digits; ++i) {
        std::vector<int> next(ways.size() + 81);
        for (std::size_t s = 0; s < ways.size(); ++s)
            for (int d = 0; d <= 9; ++d)
                next[s + d * d] += ways[s];
        ways.swap(next);
    }

    int total = 0;
    for (int s = 1; s < static_cast<int>(ways.size()); ++s)
        if (reaches_89(s))
            total += ways[s];
    std::cout << total << '\n';
}
