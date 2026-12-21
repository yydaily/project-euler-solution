#include <iostream>
#include <vector>
#include <iomanip>

double solve(int n) {
    std::vector<double> prob(2*n);
    prob[0] = 1;
    for (int m = 1; m < 2*n; ++m) {
        for (int k = m-1; k >= 0; --k) {
            double v = (k+1)*prob[k];
            if (k > 0) v += (m-k)*prob[k-1];
            prob[k] = v/m;
        }
    }
    return prob[n-1];
}

int main() {
    std::cout << std::fixed << std::setprecision(10) << solve(80) << '\n';
}
