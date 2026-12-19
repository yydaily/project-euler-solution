#include <iostream>
#include <vector>
#include <cmath>

long long below(long long n) {
    long long limit = n-1;
    int root = (int)std::sqrt(limit);
    while ((long long)root*root > limit) --root;
    while ((long long)(root+1)*(root+1) <= limit) ++root;
    int size = (root+1)/2;
    std::vector<signed char> mu(size, 2), coeff(size, 1);


    mu[0] = 1;
    // Index i represents 2*i+1. The value 2 marks an untouched number.
    for (int i = 1; i < size; ++i) {
        if (mu[i] != 2) continue;
        int p = 2*i+1, extra = p%4 == 3 ? 1 : 0;
        for (int j = i; j < size; j += p) {
            int prev = mu[j] == 2 ? 1 : mu[j];
            coeff[j] = (-coeff[j] + extra*prev);
            mu[j] = (-prev);
        }
        if ((long long)p*p <= root) {
            for (int j = p*p/2; j < size; j += p*p) {
                coeff[j] = (extra*mu[j]);
                mu[j] = 0;
            }
            if ((long long)p*p*p <= root)
                for (int j = p*p*p/2; j < size; j += p*p*p) coeff[j] = 0;
        }
    }
    long long total = 0;
    for (int i = 0; i < size; ++i) {
        if (coeff[i] == 0) continue;
        long long d = 2*i+1;
        total += coeff[i]*((limit/(d*d)+3)/4);
    }
    return total;
}

int main() {
    std::cout << below(10000000000000000LL) << '\n';
}
