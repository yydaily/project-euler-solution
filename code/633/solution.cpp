#include <iostream>
#include <vector>
#include <cmath>
#include <iomanip>

double density(int limit, int k) {
    const double pi = std::acos(-1.0);
    std::vector<bool> composite(limit+1);
    std::vector<double> d(k+1);
    d[0] = 6/(pi*pi);
    for (int p = 2; p <= limit; ++p) {
        if (composite[p]) continue;
        if (p <= limit/p)
            for (int i = p*p; i <= limit; i += p) composite[i] = true;
        double w = 1.0/((double)p*p-1);
        for (int j = k; j > 0; --j) d[j] += d[j-1]*w;
    }
    return d[k];
}

int main() {
    std::cout << std::scientific << std::setprecision(4) << density(10000000, 7) << '\n';
}
