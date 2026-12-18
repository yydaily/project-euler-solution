#include <iostream>
#include <cmath>

using namespace std;
using i64 = long long;

int gcd(int a, int b) {
    while (b != 0) {
        int r = a % b;
        a = b;
        b = r;
    }
    return a;
}

i64 countTriples(int limit) {
    int bound = limit - 1;
    i64 total = 0;
    for (int m = 1; m * m <= bound; m += 2) {
        int last = (int) sqrt((bound + m * m) / 2) - m;
        for (int n = 1; n <= last; ++n) {
            if (gcd(m, n) != 1)
                continue;
            int base = m * m + 2 * n * n;
            int cost = base + 4 * m * n;
            // Two orders for unequal sides, one for the symmetric case.
            total += 2 * (bound / cost) + bound / (cost + base);
        }
    }
    return total;
}

int main() {
    cout << countTriples(100000000) << '\n';
}
