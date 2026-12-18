#include <iostream>

using namespace std;
using i64 = long long;

const i64 LIMIT = 1000000000000000LL;

int gcd(int x, int y) {
    while (y != 0) {
        int r = x % y;
        x = y;
        y = r;
    }
    return x;
}

i64 arrangements(int m, int n) {
    i64 ways = 1, bound = LIMIT * m * n;
    for (int k = 2; k <= m; ++k) {
        i64 choose = 1;
        for (int i = 1; i <= n; ++i)
            choose = choose * ((k - 1) * n + i) / i;
        if (ways > bound / choose)
            return bound + 1;
        ways *= choose;
    }
    return ways;
}

i64 solve() {
    i64 total = 0;
    for (int m = 2; arrangements(m, 1) <= m * LIMIT; ++m) {
        for (int n = 1; arrangements(m, n) <= LIMIT * m * n; ++n) {
            // Only rotations by a multiple of m can fix a coloring.
            i64 fixed = 0;
            for (int j = 0; j < n; ++j)
                fixed += arrangements(m, gcd(n, j));
            i64 count = fixed / (m * n);
            if (count <= LIMIT)
                total += count;
        }
    }
    return total;
}

int main() {
    cout << solve() << '\n';
}
