#include <iostream>
#include <vector>
#include <iomanip>
#include <algorithm>
#include <cmath>

double solve(int k, int m) {
    std::vector counts(k, std::vector<int>(5));
    int r = 306;
    for (int i = 0; i < k; ++i)
        for (int j = 0; j < m; ++j) {
            ++counts[i][r%5];
            r = r*r%10007;
        }
    std::vector<double> a(k), b(k);
    while (true) {
        double error = 0;
        for (int i = 0; i < k; ++i) {
            const auto& c = counts[i];
            double x = a[i], y = a[(i*i+1)%k];
            b[i] = (c[0]+c[1]*x*x+c[2]*a[2*i%k]+c[3]*y*y*y+c[4]*x*a[(i+1)%k])/m;
            error = std::max(error, std::abs(b[i]-a[i]));
        }
        if (error < 1e-14) return b[0];
        a.swap(b);
    }
}

int main() {
    std::cout << std::fixed << std::setprecision(8) << solve(500, 10) << '\n';
}
