#include <algorithm>
#include <iostream>
#include <string>

constexpr int powers[] = {1, 10, 100, 1000, 10000, 100000, 1000000, 10000000};
constexpr int factorial[] = {1, 1, 2, 6, 24, 120, 720, 5040, 40320, 362880};

int search(const std::string& digits, int sum) {
    int total = 0;
    const auto k = digits.size();
    if (k >= 2 && powers[k - 1] <= sum && sum < powers[k]) {
        // The factorial sum is the only possible solution for this group of digits.
        std::string candidate = std::to_string(sum);
        std::sort(candidate.begin(), candidate.end());
        if (candidate == digits)
            total = sum;
    }

    // 8 * 9! < 10^7, and the smallest number grows tenfold with each extra digit.
    if (k == 7)
        return total;

    // Nondecreasing digits visit each combination exactly once.
    for (char digit = digits.empty() ? '0' : digits.back(); digit <= '9'; ++digit)
        total += search(digits + digit, sum + factorial[digit - '0']);
    return total;
}

int main() {
    std::cout << search("", 0) << '\n';
}
