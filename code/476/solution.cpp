#include <algorithm>
#include <cmath>
#include <cstdio>

double solve(int n) {
    double sum = 0, correction = 0;
    long long count = 0;
    for (int a = 1; 2*a <= n; a++) {
        for (int b = a; a+b <= n; b++) {
            double group = 0;
            for (int c = b; c < a+b; c++) {
                double s = (a+b+c)*0.5;
                double x = s-a, y = s-b, z = s-c;
                double r2 = x*y*z/s;
                double u = std::sqrt(y*z/(b*c)), v = std::sqrt(x*z/(a*c));
                double first = (1-u)/(1+u), second = (1-v)/(1+v);
                double third = std::max(first*first, second);
                group += r2*(1+first*first+third*third);
            }
            // Compensate when accumulating rows of very different magnitudes.
            double add = group-correction;
            double next = sum+add;
            correction = (next-sum)-add;
            sum = next;
            count += a;
        }
    }
    return std::acos(-1.0)*sum/count;
}

int main() {
    std::printf("%.5f\n", solve(1803));
}
