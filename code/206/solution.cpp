#include <iostream>
#include <vector>

bool matches(long long square) {
    for (int digit = 9; digit >= 1; --digit, square /= 100)
        if (square % 10 != digit) return false;
    return true;
}

int main() {
    // After removing two trailing zeros, the square ends in 9.
    std::vector<long long> roots{3, 7};
    long long place = 10;
    for (int digit : {8, 7, 6}) {
        std::vector<long long> candidates;
        for (auto suffix : roots) {
            for (int pair = 0; pair < 100; ++pair) {
                long long root = pair * place + suffix;
                if (root * root / (10 * place) % 10 == digit)
                    candidates.push_back(root);
            }
        }
        roots.swap(candidates);
        place *= 100;
    }

    // The reduced square lies between 10^16 and 1.93 * 10^16.
    for (int prefix = 10; prefix <= 13; ++prefix) {
        for (auto suffix : roots) {
            long long root = prefix * place + suffix;
            if (matches(root * root)) {
                std::cout << 10 * root << '\n';
                return 0;
            }
        }
    }
}
