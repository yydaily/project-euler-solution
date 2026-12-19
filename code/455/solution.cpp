#include <iostream>
#include <vector>

long long power(long long a, long long e, long long mod) {
    long long r = 1;
    for (; e > 0; e >>= 1) {
        if ((e & 1) != 0) r = r * a % mod;
        a = a * a % mod;
    }
    return r;
}

int main() {
    std::vector<int> seed(10000);
    for (int n = 0; n < 10000; n++) {
        int x = 0;
        while (true) {
            int y = (int) power(n, x + 10000, 10000);
            if (y == x) break;
            x = y;
        }
        seed[n] = x;
    }

    long long sum = 0;
    for (int n = 2; n <= 1000000; n++) {
        if (n % 10 == 0) continue;
        long long x = seed[n % 10000];
        // One extra digit is determined by the preceding digits.
        for (long long m = 10000; m < 1000000000; m *= 10)
            x = power(n, x + m, 10 * m);
        sum += x;
    }
    std::cout << (sum) << '\n';
}
