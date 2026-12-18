#include <iomanip>
#include <iostream>

int main() {
    int total = 0;
    for (int k = 1; k <= 9; ++k) {
        int divisor = 10 * k - 1;
        int modulus = 100000 * divisor;
        int power = 10;
        for (int length = 2; length <= 100; ++length) {
            power = power * 10 % modulus;
            for (int digit = k; digit <= 9; ++digit) {
                // Keep enough precision to divide exactly before taking five digits.
                int numerator = digit * (power - 1) % modulus;
                if (numerator % divisor == 0) total += numerator / divisor;
            }
        }
    }
    std::cout << std::setfill('0') << std::setw(5) << total % 100000 << '\n';
}
