#include <iostream>
#include <vector>

int main() {
    int primes[] = {2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41, 43};
    std::vector<long long> roots = {0};
    long long modulus = 1;
    for (int p : primes) {
        int inverse = 1;
        while (modulus * inverse % p != 1) ++inverse;
        int residues[3]{};
        int count = 0;
        for (int r = 1; r < p; ++r) {
            if (r * r * r % p == 1) residues[count++] = r;
        }
        // Lift each existing root to the enlarged modulus.
        std::vector<long long> next(roots.size() * count);
        int j = 0;
        for (long long x : roots) {
            for (int i = 0; i < count; ++i) {
                long long t = (residues[i] + p - x % p) * inverse % p;
                next[j++] = x + t * modulus;
            }
        }
        roots.swap(next);
        modulus *= p;
    }
    long long sum = -1;
    for (long long x : roots) sum += x;
    std::cout << sum << '\n';
}
