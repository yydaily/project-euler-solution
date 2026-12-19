#include <iostream>
#include <vector>
#include <iomanip>
#include <algorithm>
#include <unordered_map>

const long long U = 10000000000000000LL;
const long long R = 14142135623730950LL;

double gain(long long x, double a, double b) {
    return x*(a/(x-U)+b/(x-R))/(2*U);
}

double refine(long long l, long long r, double a, double b, double c, double d, double best) {
    if (gain(l, c, d) <= best+1e-11 || r-l <= 1) return best;
    long long m = l+(r-l)/2;
    double t = (double)(m-l)/(r-l);
    double u = a+(c-a)*t, v = b+(d-b)*t;
    best = std::max(best, gain(m, u, v));
    best = refine(l, m, a, b, u, v, best);
    return refine(m, r, u, v, c, d, best);
}

struct Jump {
    long long pos;
    int now, old;
    Jump(long long x, int g, int h) { pos = x; now = g; old = h; }
};

double solve(int low, int high) {
    long long limit = high*U;
    std::vector<long long> grid;
    for (long long y = 0; y <= limit; y += R)
        for (long long x = y; x <= limit; x += U) grid.push_back(x);
    std::sort(grid.begin(), grid.end());
    std::unordered_map<long long, std::unordered_map<int,int>> changes;
    std::unordered_map<long long,int> slope;
    std::unordered_map<int,int> active;
    std::vector<Jump> starts;
    int old = -1;
    for (long long x : grid) {
        for (auto [v, d] : changes[x]) active[v] += d;
        changes.erase(x);
        int g = 0;
        while (active[g] != 0) ++g;
        if (g == old) continue;
        starts.emplace_back(x, g, old);
        for (const Jump& j : starts) {
            if (j.pos > limit-U-x) break;
            long long sum = x+j.pos;
            // Add pairs of left endpoints, remove pairs of right endpoints.
            for (long long step : {U,R}) {
                auto& row = changes[sum+step];
                ++row[g^j.now];
                if (j.old >= 0) --row[old^j.old];
            }
            int dot = (g == j.now ? 1 : 0) - (old == j.now ? 1 : 0)
                    - (g == j.old ? 1 : 0) + (j.old >= 0 && old == j.old ? 1 : 0);
            int change = dot*(x == j.pos ? 1 : 2);
            slope[sum] += change;
        }
        old = g;
    }

    long long a = 0, b = 0, last = 0;
    int da = 0, db = 0;
    double best = 0;
    for (long long x : grid) {
        long long c = a+da*(x-last), d = b+db*(x-last);
        if (x >= low*U) {
            best = std::max(best, gain(x, c, d));
            if (last >= low*U) best = refine(last, x, a, b, c, d, best);
        }
        da += slope[x-U];
        db += slope[x-R];
        last = x;
        a = c;
        b = d;
    }
    return best;
}

int main() {
    std::cout << std::fixed << std::setprecision(8) << solve(200, 500) << '\n';
}
