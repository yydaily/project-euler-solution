#include <iostream>
#include <vector>
#include <cmath>

long long solve(int n) {
    const double pi = std::acos(-1.0);
    long long total = 0;
    for (int s = 5; s <= n-11; ++s)
        for (int p = 5; 2*p < n-s; ++p) {
            int b = s+p;
            for (int q = p+1; q <= n-s-p; ++q) {
                int a = s+q;
                double d = p+q-2*pi;
                double delta = a*a-b*b;
                double alpha = std::acos((delta+d*d)/(2*a*d));
                double gamma = std::acos((delta-d*d)/(2*b*d));
                total += (int)((a*alpha+b*gamma)/pi);
            }
        }
    return total;
}

int main() {
    std::cout << solve(500) << '\n';
}
