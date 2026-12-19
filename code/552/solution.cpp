#include <iostream>
#include <vector>

long long inverse(long long a, long long p) {
    long long b = p, x = 1, y = 0;
    while (b != 0) {
        long long r = a%b, next = x-a/b*y;
        a = b;
        b = r;
        x = y;
        y = next;
    }
    return x < 0 ? x+p : x;
}

long long solve(int n) {
    std::vector<bool> composite(n+1);
    std::vector<int> primes(n);
    int size = 0;
    for (int p = 2; p <= n; ++p) {
        if (composite[p]) continue;
        primes[size++] = p;
        if (p <= n/p)
            for (int j = p*p; j <= n; j += p) composite[j] = true;
    }
    std::vector<long long> residues(size), products(size, 1), found(size);

    long long total = 0;
    for (int i = 0; i < size; ++i) {
        int p = primes[i];
        total += found[i];
        long long digit = (i+1+p-residues[i])*inverse(products[i], p)%p;
        // Track only residues modulo primes whose constraints are still pending.
        for (int j = i+1; j < size; ++j) {
            int q = primes[j];
            residues[j] = (residues[j]+products[j]*digit)%q;
            products[j] = products[j]*p%q;
            if (residues[j] == 0) found[j] = q;
        }
    }
    return total;
}

int main() {
    std::cout << solve(300000) << '\n';
}
