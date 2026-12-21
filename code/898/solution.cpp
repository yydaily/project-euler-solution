#include <iostream>
#include <algorithm>
#include <cmath>
#include <iomanip>
#include <vector>
struct State {
    double score, heads, tails;
};

std::vector<State> left;
std::vector<double> prefix, suffix;

double visit(int p, int end, double score, double x, double y) {
    if (p < end) {
        double a = p/100.0, b = (100-p)/100.0, step = log(b/a);
        return visit(p+1, end, score+step, x*b*b, y*a*a)
             + visit(p+1, end, score-step, x*a*a, y*b*b)
             + visit(p+1, end, score, x*2*a*b, y*2*a*b);
    }
    if (end == 37) {
        left.push_back({score, x, y});
        return 0;
    }
    int lo = 0, hi = left.size();
    while (lo < hi) {
        int mid = (lo+hi)/2;
        if (left[mid].score < -score) lo = mid+1;
        else hi = mid;
    }
    return x*suffix[lo] + y*prefix[lo];
}

double solve() {
    visit(25, 37, 0, 1, 1);
    std::sort(left.begin(), left.end(), [](const State& a, const State& b) {
        return a.score < b.score;
    });
    int n = left.size();
    prefix.resize(n+1);
    suffix.resize(n+1);
    for (int i = 0; i < n; ++i) prefix[i+1] = prefix[i] + left[i].tails;
    for (int i = n-1; i >= 0; --i) suffix[i] = suffix[i+1] + left[i].heads;
    return visit(37, 50, 0, 1, 1) / 2;
}

int main() {
    std::cout << std::fixed << std::setprecision(10) << solve() << '\n';
}
