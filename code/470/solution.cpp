#include <cmath>
#include <iostream>
#include <vector>

long long solve(int n) {
    std::vector<std::vector<long long>> sums(n+1, std::vector<long long>(n+1));
    std::vector<int> faces(n);
    double total = 0;
    for (int d = 1; d <= n; d++) {
        // Add only subsets whose largest visible face is d.
        for (int mask = 1 << (d-1); mask < (1 << d); mask++) {
            int k = 0;
            for (int x = 1; x <= d; x++)
                if ((mask & (1 << (x-1))) != 0) faces[k++] = x;
            sums[k][0] += d;
            long long num = 0, den = 1;
            for (int t = 1; t <= n; t++) {
                long long gain = 0;
                for (int i = k-1; i >= 0 && faces[i]*den > num; i--)
                    gain += faces[i]*den-num;
                den *= k;
                long long m = gain/den;
                if (m == 0) break;
                // Sum the marginal profits over all positive integer costs.
                sums[k][t] += m*gain - m*(m+1)/2*den;
                num = k*num+gain;
            }
        }
        if (d < 4) continue;
        double visits = 0;
        long long choose = 1;
        for (int k = 1; k <= d; k++) {
            visits += 1.0/choose;
            double rewards = 0;
            for (int t = n; t >= 0; t--) rewards = rewards/k+sums[k][t];
            total += visits*rewards;
            choose = choose*(d-k)/k;
        }
    }
    return std::llround(total);
}

int main() {
    std::cout << solve(20) << '\n';
}
