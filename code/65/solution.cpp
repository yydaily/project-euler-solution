#include "../template/bigint.cpp"
#include <iostream>
#include <sstream>

int main() {
    // Numerators before and at the first convergent, [2].
    BigInteger previous = 1, current = 2;
    for (int i = 2; i <= 100; ++i) {
        int coefficient = (i % 3 == 0) ? 2 * (i / 3) : 1;
        BigInteger next = current * coefficient + previous;
        previous = current;
        current = next;
    }

    std::ostringstream digits;
    digits << current;
    int sum = 0;
    for (char digit : digits.str())
        sum += digit - '0';
    std::cout << sum << '\n';
}
