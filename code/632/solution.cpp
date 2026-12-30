#include <algorithm>
#include <cmath>
#include <iostream>
#include <vector>

long long solve(int limit) {
    const int mod = 1000000007;
    int root = (int)std::sqrt(limit);
    std::vector<bool> composite(root+1);
    std::vector<int> primes;
    for (int p = 3; p <= root; p += 2) {
        if (composite[p]) continue;
        primes.push_back(p);
        for (int i = p*p; i <= root; i += 2*p) composite[i] = true;
    }

    int block = std::max(32768, root);
    std::vector<int> factors(block);
    std::vector<unsigned char> omega(block);
    std::vector<long long> c(16);
    long long n = (long long)limit*limit;
    for (int lo = 1; lo <= limit; lo += 2*block) {
        int size = std::min(block, (limit-lo)/2+1);
        std::fill_n(factors.begin(), size, 1);
        std::fill_n(omega.begin(), size, 0);
        for (int p : primes) {
            for (int pass = 0; pass < 2; ++pass) {
                int step = pass == 0 ? p : p*p;
                int first = (lo+step-1)/step*step;
                if (first%2 == 0) first += step;
                for (int j = (first-lo)/2; j < size; j += step) {
                    if (pass == 0) {
                        factors[j] *= p;
                        ++omega[j];
                    } else {
                        factors[j] = 0;
                    }
                }
            }
        }

        // Pair each odd squarefree d with 2*d. At most one large prime remains.
        for (int j = 0; j < size; ++j) {
            if (factors[j] == 0) continue;
            long long d = lo+2*j;
            int k = omega[j] + (factors[j] < d ? 1 : 0);
            long long q = n/(d*d);
            c[k] += q;
            c[k+1] += q/4;
        }
    }
    for (int j = 15; j > 0; --j) {
        int choose = 1;
        for (int i = j-1; i >= 0; --i) {
            choose = choose*(i+1)/(j-i);
            c[i] -= choose*c[j];
        }
    }
    long long product = 1;
    for (long long v : c)
        if (v > 0) product = product*(v%mod)%mod;
    return product;
}

int main() {
    std::cout << solve(100000000) << '\n';
}
