#include <iostream>

long long solve(int digits) {
    long long power = 1, wins = 0;
    for (int length = 1; length <= digits; ++length) {
        long long losing = power - wins;  // Includes zero.
        wins += 9 * (length % 2 == 1 ? power : losing);
        power *= 10;
    }
    return wins;
}

int main() {
    std::cout << solve(18) << '\n';
}
