#include <algorithm>
#include <iostream>
#include <vector>

static int coefficient(int r, int a) {
    int u = 1, v = 0, s = a;
    while (s != 0) {
        int q = r / s;
        int t = r - q * s;
        r = s;
        s = t;
        t = u - q * v;
        u = v;
        v = t;
    }
    return r == 1 ? (-2 * u % a + a) % a : 0;
}

int main() {
    int limit = 20000000;
    std::vector<int> best(limit + 1);
    for (int n = 3; n <= limit; n++) best[n] = n % 8 == 0 ? n / 2 + 1 : 1;
    for (int a = 3; a * a <= limit; a++) {
        int end = limit / a;
        std::vector<int> table(a);
        for (int r = 1; r < a && r <= end - a; r++) table[r] = coefficient(r, a);
        for (int b = a + 1; b <= end; b++) {
            int t = table[b % a];
            if (t == 0) continue;
            int n = a * b, x = 1 + b * t;
            int high = std::max(x, n - x);
            // If 8 divides n, shifting both roots by n/2 gives another pair.
            if (n % 8 == 0) high = std::max(high, n + n / 2 - high);
            best[n] = std::max(best[n], high);
        }
    }
    long long sum = 0;
    for (int n = 3; n <= limit; n++) sum += best[n];
    std::cout << (sum) << '\n';
}
