#include <iostream>
#include <algorithm>
#include <cmath>
#include <stdexcept>
#include <vector>

using namespace std;
using i64 = long long;

i64 solve(int n) {
    int root = (int) sqrt(n);
    vector<int> factor(n + 1), base(n + 1), price(n + 1), owner(n + 1);
    vector<int> row(root + 1);
    vector<vector<int>> gain(root + 1);
    vector<int> small, large;
    i64 total = 1;
    for (int p = 2; p <= n; ++p) {
        if (factor[p] != 0) continue;
        for (int x = p; x <= n; x += p) factor[x] = p;
        int power = p;
        while (power <= n / p) power *= p;
        base[p] = power;
        total += power;
        if (p <= root) small.push_back(p);
        else large.push_back(p);
    }

    // Columns are large primes. Each row also has a private zero-gain column.
    for (int p : small) {
        gain[p].resize(n / p + 1);
        for (int q : large) {
            if (q > n / p) break;
            int x = p * q;
            while (x <= n / p) x *= p;
            gain[p][q] = max(0, x - base[p] - q);
            row[p] = max(row[p], gain[p][q]);
        }
    }

    // Store slack + 1, reserving 0 for unseen and -1 for visited columns.
    vector<int> parent(n + 1), slack(n + 1);
    for (int p : small) {
        owner[0] = p;
        vector<int> seen, active;
        int j = 0;
        do {
            seen.push_back(j);
            slack[j] = -1;
            int i = owner[j];
            for (int q = i; q < (int) gain[i].size(); ++q) {
                if (q != i && gain[i][q] == 0) continue;
                if (slack[q] < 0) continue;
                int gap = row[i] + price[q] - gain[i][q];
                if (slack[q] == 0 || gap + 1 < slack[q]) {
                    if (slack[q] == 0) active.push_back(q);
                    slack[q] = gap + 1;
                    parent[q] = j;
                }
            }
            int delta = n + 1;
            for (int q : active) {
                if (slack[q] > 0 && slack[q] - 1 < delta) {
                    delta = slack[q] - 1;
                    j = q;
                }
            }
            for (int q : seen) {
                row[owner[q]] -= delta;
                price[q] += delta;
            }
            for (int q : active) {
                if (slack[q] > 0) slack[q] -= delta;
            }
        } while (owner[j] != 0);
        while (j != 0) {
            owner[j] = owner[parent[j]];
            j = parent[j];
        }
        for (int q : active) slack[q] = 0;
    }

    // Check the matching's upper bound against every integer, even multi-prime ones.
    for (int p : small) price[p] = row[p];
    i64 upper = 1;
    for (int p = 2; p <= n; ++p) {
        if (owner[p] != 0) total += gain[owner[p]][p];
        upper += base[p] + price[p];
        int budget = 0;
        for (int t = p; t > 1; ) {
            int q = factor[t];
            budget += base[q] + price[q];
            while (t % q == 0) t /= q;
        }
        if (budget < p) throw logic_error("Insufficient budget");
    }
    if (total != upper) throw logic_error("Uncertified matching");
    return total;
}

int main() {
    cout << solve(200000) << '\n';
}
