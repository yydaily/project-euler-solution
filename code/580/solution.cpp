#include <algorithm>
#include <iostream>
#include <vector>
#include <cmath>

long long below(long long n) {
    long long limit = n-1;
    int root = (int)std::sqrt(limit);
    while ((long long)root*root > limit) --root;
    while ((long long)(root+1)*(root+1) <= limit) ++root;
    int bound = (int)std::sqrt(root);
    std::vector<bool> composite(bound+1);
    for (int p = 3; p <= bound; p += 2)
        if (!composite[p])
            for (int j = p*p; j <= bound; j += 2*p) composite[j] = true;

    const int block = 1 << 16;
    int size = (root+1)/2;
    std::vector<signed char> mu(block), coeff(block);
    std::vector<int> product(block);
    long long total = 0;
    for (int lo = 0; lo < size; lo += block) {
        int length = std::min(block, size-lo);
        for (int j = 0; j < length; j++) mu[j] = coeff[j] = product[j] = 1;
        // A local index j represents the odd number 2*(lo+j)+1.
        for (int p = 3; p <= bound; p += 2) {
            if (composite[p]) continue;
            int extra = p%4 == 3 ? 1 : 0;
            for (int j = (p/2+p-lo%p)%p; j < length; j += p) {
                product[j] *= p;
                coeff[j] = -coeff[j]+extra*mu[j];
                mu[j] = -mu[j];
            }
            int square = p*p;
            for (int j = (square/2+square-lo%square)%square; j < length; j += square) {
                product[j] *= p;
                coeff[j] = extra*mu[j];
                mu[j] = 0;
            }
            if ((long long)square*p <= root) {
                int cube = square*p;
                for (int j = (cube/2+cube-lo%cube)%cube; j < length; j += cube)
                    coeff[j] = 0;
            }
        }

        for (int j = 0; j < length; j++) {
            long long d = 2*(lo+j)+1;
            int value = coeff[j];
            // Unless both coefficients vanished, at most one prime is missing.
            if (product[j] != d)
                value = -value + ((d/product[j])%4 == 3 ? mu[j] : 0);
            if (value != 0) total += value*((limit/(d*d)+3)/4);
        }
    }
    return total;
}

int main() {
    std::cout << below(10000000000000000LL) << '\n';
}
