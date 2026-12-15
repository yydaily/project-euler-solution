#include <algorithm>
#include <iostream>
#include <string>

bool isPrime(int n) {
    if (n < 2 || n % 2 == 0)
        return n == 2;
    for (int d = 3; d * d <= n; d += 2)
        if (n % d == 0)
            return false;
    return true;
}

int main() {
    // For 2 <= k <= 9, only k = 7 and 4 have digit sums not divisible by 3.
    // Descending permutations give the largest prime first.
    for (std::string digits : {"7654321", "4321"}) {
        do {
            int candidate = std::stoi(digits);
            if (isPrime(candidate)) {
                std::cout << candidate << '\n';
                return 0;
            }
        } while (std::prev_permutation(digits.begin(), digits.end()));
    }
}
