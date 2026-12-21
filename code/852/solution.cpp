#include <iostream>
#include <algorithm>
#include <iomanip>
#include <sstream>
double choose(int n, int k) {
    double value = 1;
    for (int i = 1; i <= k; ++i) value *= double(n-i+1)/i;
    return value;
}

std::string solve(int n) {
    constexpr int horizon = 1000;
    double scale[horizon+1] = {1};
    int shift[horizon];
    for (int t = 0; t < horizon; ++t) {
        double r = scale[t]/2;
        shift[t] = r < 1.0/3 ? 1 : 0;
        scale[t+1] = shift[t] == 1 ? 3*r : r;
    }
    double score = 40*n;
    for (int f = 1; f <= n; ++f) {
        for (int u = 1; u <= n; ++u) {
            double odds = double(u)/f;
            double loss[2][21] = {};
            for (int t = horizon; t >= 0; --t) {
                double r = odds*scale[t]/59049;
                for (int i = 0; i <= 20; ++i, r *= 3) {
                    double best = 70*std::min(1.0,r);
                    if (t < horizon && i > 0 && i < 20) {
                        int j = i-shift[t], next = (t+1)%2;
                        best = std::min(best, 1+r+(loss[next][j]+loss[next][j+1])/2);
                    }
                    loss[t%2][i] = best;
                }
            }
            double weight = choose(n,f)*choose(n,u)/choose(2*n,f+u);
            score -= weight*loss[0][10]/(1+odds);
        }
    }
    std::ostringstream out;
    out << std::fixed << std::setprecision(6) << score;
    return out.str();
}

int main() {
    std::cout << solve(50) << '\n';
}
