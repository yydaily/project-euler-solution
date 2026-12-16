#include <array>
#include <iostream>

constexpr int divisors[] = {2, 3, 5, 7, 11, 13, 17};

long long search(std::array<int, 10>& digits, int pos, int used) {
    if (pos < 0) {
        long long number = 0;
        for (int digit : digits)
            number = number * 10 + digit;
        return number;
    }

    long long total = 0;
    for (int digit = 0; digit <= 9; ++digit) {
        int bit = 1 << digit;
        if ((used & bit) || (pos == 0 && digit == 0))
            continue;

        // Fill right to left, checking each new triple starting with the divisor 17.
        if (pos >= 1 && pos <= 7) {
            int triple = 100 * digit + 10 * digits[pos + 1] + digits[pos + 2];
            if (triple % divisors[pos - 1] != 0)
                continue;
        }
        digits[pos] = digit;
        total += search(digits, pos - 1, used | bit);
    }
    return total;
}

int main() {
    std::array<int, 10> digits{};
    std::cout << search(digits, 9, 0) << '\n';
}
