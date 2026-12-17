#include <iostream>
#include <vector>

int main() {
    constexpr int rings = 100000, limit = 12 * rings + 5;
    std::vector<bool> prime(limit + 1, true);
    prime[0] = prime[1] = false;
    for (int p = 2; p * p <= limit; ++p)
        if (prime[p])
            for (int n = p * p; n <= limit; n += p)
                prime[n] = false;

    int count = 2; // Tiles 1 and 2
    for (int r = 2; r <= rings; ++r) {
        int x = 6 * r;
        if (!prime[x - 1])
            continue;
        if (prime[x + 1] && prime[2 * x + 5] && ++count == 2000) {
            std::cout << 3LL * r * (r - 1) + 2 << '\n';
            return 0;
        }
        if (prime[x + 5] && prime[2 * x - 7] && ++count == 2000) {
            std::cout << 3LL * r * (r + 1) + 1 << '\n';
            return 0;
        }
    }
    return 1;
}
