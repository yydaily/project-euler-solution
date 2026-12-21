#include <iostream>
#include <cstdlib>
#include <vector>
using I = long long;
const I MOD = 1000000007;
struct Edge {
    int i, j;
    I t;
    Edge(int i, int j, I t) : i(i), j(j), t(t) {}
};

I power(I w, I e) {
    e = (e % (MOD-1) + MOD-1) % (MOD-1);
    I v = 1;
    while (e > 0) {
        if (e % 2 == 1) v = v*w % MOD;
        w = w*w % MOD;
        e /= 2;
    }
    return v;
}

bool add(std::vector<Edge>& bounds, int i, int j, I t) {
    if (i == -j) return t >= 0;
    if (i == j) {
        j = 0;
        t = (t < 0 ? t-1 : t)/2;
    }
    if (abs(i) < abs(j)) {
        int tmp = i;
        i = j;
        j = tmp;
    }
    for (Edge& e : bounds) {
        if (e.i == -i && e.j == -j && e.t < -t) return false;
        if (e.i == i && e.j == j) {
            if (t < e.t) e.t = t;
            return true;
        }
    }
    bounds.push_back(Edge(i,j,t));
    return true;
}

I eliminate(int n, std::vector<I> weights, const std::vector<Edge>& bounds) {
    if (n == 0) return 1;
    I w = weights[n], total = 0;
    std::vector<Edge> edges, rest;
    for (Edge e : bounds) {
        if (abs(e.i) == n) edges.push_back(e);
        else rest.push_back(e);
    }
    for (int k = 0; k < (int)edges.size(); ++k) {
        Edge e = edges[k];
        int a = e.i/n;
        std::vector<Edge> child = rest;
        bool valid = true;
        // Set x_n to this endpoint and break ties by order of appearance.
        for (int l = 0; l < (int)edges.size(); ++l) {
            if (k == l) continue;
            Edge f = edges[l];
            int sign = a*(f.i/n);
            I t = f.t - sign*e.t - (sign == 1 && l < k ? 1 : 0);
            if (!add(child, f.j, -sign*e.j, t)) {
                valid = false;
                break;
            }
        }
        if (!valid) continue;
        std::vector<I> reduced = weights;
        int j = abs(e.j);
        if (j != 0) reduced[j] = weights[j] * (a*e.j < 0 ? w : power(w,-1)) % MOD;
        I scale = power(w, a*e.t + (a > 0 ? 1 : 0));
        I term = scale * eliminate(n-1, reduced, child) % MOD;
        total = (total + MOD + a*term) % MOD;
    }
    return total * power(w-1,-1) % MOD;
}

I solve() {
    std::vector<I> seq(1000);
    seq[0] = 1;
    seq[1] = 7;
    for (int i = 2; i < 1000; ++i)
        seq[i] = (7*seq[i-1] + seq[i-2]*seq[i-2]) % MOD;
    I total = 0;
    for (int k = 0; k < 1000; k += 10) {
        std::vector<Edge> bounds;
        int index = k;
        for (int i = 1; i <= 5; ++i) {
            add(bounds,-i,0,0);
            for (int j = i+1; j <= 5; ++j)
                add(bounds,j,i,seq[index++]);
        }
        std::vector<I> weights = {1,2,3,5,7,11};
        total = (total + eliminate(5, weights, bounds)) % MOD;
    }
    return total;
}

int main() {
    std::cout << solve() << '\n';
}
