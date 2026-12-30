#include <algorithm>
#include <cmath>
#include <iomanip>
#include <iostream>
#include <limits>
#include <utility>
#include <vector>

constexpr double INF = std::numeric_limits<double>::infinity();

double time(int dx, int y, int z) {
    if (y == z) return (double) dx/y;
    return std::hypot(dx, z-y)*std::log1p((double)(z-y)/y)/(z-y);
}

double upperBound(int d) {
    // Use rounded points only to obtain a feasible path.
    std::vector<int> y(d+1);
    std::vector<double> dist(d+1);
    y[0] = 1;
    for (int x = 1; x <= d; x++) {
        y[x] = (int)std::round(std::sqrt(1+x*(d-x)));
        double best = INF;
        if (x == 1 || x == d) {
            int z = std::max(y[x-1], y[x]);
            for (int t = 1; t <= z; t++)
                best = std::min(best, dist[x-1]+std::log(t)+time(1, t, z));
        } else {
            for (int i = std::max(0, x-64); i < x; i++)
                best = std::min(best, dist[i]+time(x-i, y[i], y[x]));
        }
        dist[x] = best;
    }
    return dist[d]+1e-9;
}

struct Step {
    int dx, dy;
    double factor;
    Step(int k, int h) {
        dx = k;
        dy = h;
        factor = std::hypot(k, h)/h;
    }
};

std::vector<Step> steps(int cap, int d) {
    std::vector<Step> result;
    for (int k = 2; k <= d && k*k <= 8*cap; k++) {
        for (int h = 1; h < cap; h++) {
            // Find the lattice point just above this primitive segment.
            int a = 1;
            while (a < k && (a*h+1)%k != 0) a++;
            if (a == k) continue;
            int b = (a*h+1)/k;
            int q = k*k+h*h, m = k*a+h*b;
            if ((double)k*m*(q-m) <= (double)q*(cap+h)*(cap+h)/cap) {
                result.push_back(Step(k, h));
                result.push_back(Step(k, -h));
            }
        }
    }
    return result;
}

double solve(int d) {
    if (d == 0) return 0;
    double half = d/2.0, c = std::cosh(upperBound(d)/2);
    c *= c;
    double e = c-1-half*half;
    std::vector<int> low(d+1), high(d+1);
    int cap = 0;
    for (int x = 0; x <= d; x++) {
        double u = (x-half)*(x-half);
        double mid = c+e-u, r = 2*std::sqrt(c*e*(1-u/(c-1)));
        low[x] = std::max(1, (int)std::sqrt(std::max(0.0, mid-r)));
        high[x] = (int)std::ceil(std::sqrt(mid+r));
        cap = std::max(cap, high[x]);
    }

    std::vector<Step> moves = steps(cap, d);
    std::vector<double> logY(cap+1);
    for (int y = 1; y <= cap; y++) logY[y] = std::log(y);
    std::vector<double> unit(cap+1);
    for (int h = 1; h <= cap; h++) unit[h] = std::hypot(1, h)/h;
    int center = d/2, maxStep = moves.empty() ? 1 : moves.back().dx;
    std::vector<std::vector<double>> dist(center+1);
    double answer = INF;
    // Beyond center consider only the first edge entering the right half.
    for (int x = 0; x <= std::min(d, center+maxStep); x++) {
        std::vector<double> cur(high[x]-low[x]+1);
        for (int y = low[x]; y <= high[x]; y++) {
            double best = x == 0 ? logY[y] : INF;
            if (x > 0 && x <= center+1) {
                for (int z = low[x-1]; z <= high[x-1]; z++) {
                    double cost = y == z ? 1.0/y : unit[std::abs(y-z)]*std::abs(logY[y]-logY[z]);
                    best = std::min(best, dist[x-1][z-low[x-1]]+cost);
                }
            }
            cur[y-low[x]] = best;
        }
        for (Step s : moves) {
            int p = x-s.dx;
            if (p < 0) break;
            if (p > center) continue;
            int lo = std::max(low[x], low[p]+s.dy);
            int hi = std::min(high[x], high[p]+s.dy);
            for (int y = lo; y <= hi; y++) {
                int z = y-s.dy, i = y-low[x];
                double t = dist[p][z-low[p]]+s.factor*(logY[y]-logY[z]);
                if (t < cur[i]) cur[i] = t;
            }
        }
        if (x > center) {
            // The reversed suffix reflects to a path from the origin to d-x.
            for (int i = 0; i < static_cast<int>(cur.size()); i++)
                answer = std::min(answer, cur[i]+dist[d-x][i]);
            continue;
        }
        // All vertical paths are covered by an upward and a downward sweep.
        for (int i = 1; i < static_cast<int>(cur.size()); i++) {
            int y = low[x]+i;
            cur[i] = std::min(cur[i], cur[i-1]+(logY[y]-logY[y-1]));
        }
        for (int i = static_cast<int>(cur.size())-2; i >= 0; i--) {
            int y = low[x]+i;
            cur[i] = std::min(cur[i], cur[i+1]+(logY[y+1]-logY[y]));
        }
        dist[x] = std::move(cur);
    }
    return answer;
}

int main() {
    std::cout << std::fixed << std::setprecision(9) << solve(10000) << '\n';
}
