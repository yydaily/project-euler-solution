#include <array>
#include <cmath>
#include <iomanip>
#include <iostream>
using namespace std;

int main() {
    constexpr int order = 10;
    // State d ends in one d, state 10+d ends in two copies.
    long double moment[20][order+1]{};
    for (int s = 0; s < 20; ++s) moment[s][0] = s < 10 ? 110 : 100;
    for (int k = 1; k <= order; ++k) {
        long double scale = pow(0.1L, k+1);
        array<long double, 20> base{}, values{};
        for (int s = 0; s < 20; ++s) {
            for (int d = 0; d < 10; ++d) {
                if (s == 10+d) continue;
                int next = s == d ? 10+d : d;
                int choose = 1;
                for (int j = 0; j < k; ++j) {
                    base[s] += choose * pow((long double)d, k-j) * moment[next][j];
                    choose = choose * (k-j) / (j+1);
                }
            }
            base[s] *= scale;
        }
        // Only the degree-k term is unknown. The contraction factor is <= 0.1.
        for (int step = 0; step < 20; ++step) {
            long double sum = 0;
            for (int d = 0; d < 10; ++d) sum += values[d];
            auto old = values;
            for (int s = 0; s < 20; ++s)
                values[s] = base[s] + scale * (sum - old[s%10] + (s < 10 ? old[s+10] : 0));
        }
        for (int s = 0; s < 20; ++s) moment[s][k] = values[s];
    }

    long double sum = 0;
    for (int n = 1; n < 100; ++n) sum += 1.0L / n;
    for (int n = 100; n < 1000; ++n) {
        if (n % 111 == 0) continue;
        int state = n%10 + (n%10 == n/10%10 ? 10 : 0);
        long double value = 0;
        for (int k = order; k >= 0; --k) value = (moment[state][k] - value) / n;
        sum += value;
    }
    cout << fixed << setprecision(10) << sum << '\n';
}
