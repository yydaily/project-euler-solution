#include <iostream>
#include <vector>
#include <cmath>

const int MOD = 1000000000;

long long solve(long long n) {
    int root = (int)std::sqrt(n);
    while ((long long)root*root > n) --root;
    while ((long long)(root+1)*(root+1) <= n) ++root;
    int size = root+(int)(n/(root+1));
    std::vector<long long> values(size+1), sums(size+1);
    for (int i = 1; i <= size; ++i) {
        long long v = i <= size-root ? n/i : size-i+1;
        values[i] = v;
        long long x = v%(2*MOD);
        sums[i] = (x*(x+1)/2-1+MOD)%MOD;
    }

    std::vector<int> primes(root);
    int count = 0;
    for (int p = 2; p <= root; ++p) {
        long long before = sums[size+2-p];
        if (sums[size+1-p] == before) continue;
        primes[count++] = p;
        for (int i = 1; values[i] >= (long long)p*p; ++i) {
            long long q = values[i]/p;
            int j = q > root ? i*p : size+1-(int)q;
            sums[i] = (sums[i]-p*(sums[j]-before)%MOD+MOD)%MOD;
        }
    }

    // Reinsert composites by decreasing smallest prime.
    while (count > 0) {
        int p = primes[--count];
        long long before = sums[size+2-p], square = (long long)p*p;
        int last = square > root ? (int)(n/square) : size+1-(int)square;
        for (int i = last; i > 0; --i) {
            long long q = values[i]/p;
            int j = q > root ? i*p : size+1-(int)q;
            sums[i] = (sums[i]+sums[j]-before+MOD)%MOD;
        }
    }
    return sums[1];
}

int main() {
    std::cout << solve(201820182018LL) << '\n';
}
