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
    int limit = 10000001, mod = 1000000007;
    std::vector<bool> composite(limit + 1);
    for (int i = 2; i * i <= limit; i++)
        if (!composite[i])
            for (int j = i * i; j <= limit; j += i) composite[j] = true;
    std::vector<long long> rest(limit + 1);
    std::vector<int> product(limit + 1);
    for (int i = 0; i <= limit; i++) {
        rest[i] = ((long long) i * i + 1) >> (i & 1);
        product[i] = 1;
    }
    for (int p = 5; p <= limit; p += 4) {
        if (composite[p]) continue;
        int a = 2, root;
        do {
            root = (int) power(a++, (p - 1) / 4, p);
        } while (root == 1 || root == p - 1);
        // Exactly two residue classes solve i^2 + 1 = 0 modulo p.
        for (int j = 0; j < 2; j++) {
            int start = j == 0 ? root : p - root;
            for (int i = start; i <= limit; i += p) {
                long long factor = p;
                rest[i] /= p;
                while (rest[i] % p == 0) {
                    factor *= p;
                    rest[i] /= p;
                }
                product[i] = (int) (product[i] * ((factor + 1) % mod) % mod);
            }
        }
    }
    for (int i = 0; i <= limit; i++)
        if (rest[i] > 1)
            product[i] = (int) (product[i] * ((rest[i] + 1) % mod) % mod);

    long long sum = 0;
    for (int n = 1; n < limit; n++) {
        long long term = (long long) product[n - 1] * product[n + 1] % mod;
        long long square = (long long) n * n % mod;
        sum += term * (n % 2 == 0 ? 5 : 1) - square * square % mod - 4;
    }
    std::cout << ((sum % mod + mod) % mod) << '\n';
}
