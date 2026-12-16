#include "../template/bigint.cpp"
#include <iostream>

int digit_sum(int n) {
    BigInteger root = 0, remainder = n;
    int sum = 0;
    for (int position = 0; position < 100; ++position) {
        // Extending root by digit d costs (10*root + d)^2 - (10*root)^2.
        BigInteger base = root * 20;
        int digit = 9;
        while ((base + digit) * digit > remainder)
            --digit;
        remainder -= (base + digit) * digit;
        root = root * 10 + digit;
        sum += digit;
        remainder *= 100;
    }
    return sum;
}

int main() {
    int total = 0;
    for (int n = 1, next = 1; n <= 100; ++n) {
        if (n == next * next) {
            ++next;
            continue;
        }
        total += digit_sum(n);
    }
    std::cout << total << '\n';
}
