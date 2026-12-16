#include <algorithm>
#include <array>
#include <iostream>
#include <string>

// Add mirrored digits from right to left, without a fixed integer width.
std::string reverseAndAdd(const std::string& digits) {
    std::string sum;
    int carry = 0;
    for (std::size_t i = 0; i < digits.size(); ++i) {
        int total = (digits[i] - '0') + (digits[digits.size() - 1 - i] - '0') + carry;
        sum.push_back('0' + total % 10);
        carry = total / 10;
    }
    if (carry)
        sum.push_back('1');
    std::reverse(sum.begin(), sum.end());
    return sum;
}

bool isCandidate(int firstSum) {
    std::string digits = std::to_string(firstSum);
    // The first addition has already happened. Check sums 1 through 50.
    for (int step = 1; step <= 50; ++step) {
        if (std::equal(digits.begin(), digits.begin() + digits.size() / 2, digits.rbegin()))
            return false;
        if (step < 50)
            digits = reverseAndAdd(digits);
    }
    return true;
}

int main() {
    constexpr int limit = 10'000;
    // Equal first sums have identical remaining steps. Count every starting number.
    std::array<int, 2 * limit> frequency{};
    for (int n = 1; n < limit; ++n) {
        int reversed = 0;
        for (int x = n; x > 0; x /= 10)
            reversed = reversed * 10 + x % 10;
        ++frequency[n + reversed];
    }

    int count = 0;
    for (int sum = 1; sum < 2 * limit; ++sum)
        if (frequency[sum] && isCandidate(sum))
            count += frequency[sum];
    std::cout << count << '\n';
}
