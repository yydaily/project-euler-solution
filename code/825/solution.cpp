#include <iostream>
#include <iomanip>
#include <cmath>

double solve(long long n) {
    double r = std::sqrt(3.0)-2, c = 1/(1-r);
    int cut = n < 4096 ? (int)n : 4096;
    double total = 0, power = r;
    for (int i = 2; i <= cut; ++i) {
        power *= r;
        double u = r*r + power*power;
        double v = r*(1+power*power);
        double d = v-u;
        total += (d+power*(1+r*r))/(i*d-v);
    }
    if (n > cut) {
        double a = cut-c, b = n-c;
        total += std::log(b/a) + (1/b-1/a)/2 + (1/(a*a)-1/(b*b))/12;
    }
    return total;
}

int main() {
    std::cout << std::fixed << std::setprecision(8) << solve(100000000000000) << '\n';
}
