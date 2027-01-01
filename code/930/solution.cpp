#include <iostream>
#include <cmath>
#include <iomanip>
#include <sstream>
#include <vector>
#include <algorithm>
std::vector<double> cost;
std::vector<long long> weight;
std::vector<std::vector<int>> counts;

double sum(int n, int limit, int length, int last, int copies,
           double gap, long long ways) {
    const auto& row = counts[length];
    double total = 0;
    if (length > 0) {
        long long factor = ways*weight[length];
        for (int s = 0; s < n; ++s)
            if (row[s]) total += factor*row[s] / (gap + cost[s]);
    }
    if (length+1 == limit) return total;
    auto& next = counts[length+1];
    for (int k = last; k <= n/2; ++k) {
        for (int s = 0; s < n; ++s) {
            next[s] = row[(s+n-k)%n];
            if (2*k != n) next[s] += row[(s+k)%n];
        }
        int count = k == last ? copies+1 : 1;
        total += sum(n, limit, length+1, k, count, gap+cost[k], ways*(length+1)/count);
    }
    return total;
}

double solve(int maxN, int maxM) {
    if (maxN < 2 || maxM < 2) return 0;
    // Sum over all insertions of zero frequencies in the prefix.
    cost.resize(maxN);
    weight.resize(maxM);
    long long choose = (maxM+1)*maxM/2;
    for (int r = 0; r < maxM; ++r) {
        weight[r] = (r+1)*choose;
        choose = choose*(maxM-r-1)/(r+3);
    }
    counts.assign(maxM, std::vector<int>(maxN));
    counts[0][0] = 1;
    double total = 0;
    for (int n = 2; n <= maxN; ++n) {
        for (int k = 0; k < n; ++k)
            cost[k] = 1 - std::cos(2*std::acos(-1.0)*std::min(k,n-k)/n);
        total += sum(n, maxM, 0, 1, 0, 0, 1);
    }
    return total;
}

int main() {
    std::ostringstream out;
    out << std::scientific << std::setprecision(12) << solve(12, 12);
    std::string s = out.str();
    if (s.find("e+") != std::string::npos) s.erase(s.find("e+") + 1, 1);
    std::cout << s << '\n';
}
