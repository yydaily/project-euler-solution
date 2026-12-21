#include <iostream>
#include <cmath>
#include <iomanip>
#include <sstream>
double cost[12];

double sum(int n, int limit, int length, int last, int copies,
           int residue, double gap, long long ways) {
    // Close this prefix by the unique last frequency with total zero.
    double total = gap == 0 ? 0 : ways*(length+1) / (gap + cost[(n-residue)%n]);
    if (length+1 == limit) return total;
    for (int k = last; k < n; ++k) {
        int count = k == last ? copies+1 : 1;
        total += sum(n, limit, length+1, k, count, (residue+k)%n,
                     gap+cost[k], ways*(length+1)/count);
    }
    return total;
}

double solve(int maxN, int maxM) {
    double total = 0;
    for (int n = 2; n <= maxN; ++n) {
        for (int k = 0; k < n; ++k) cost[k] = 1 - std::cos(2*std::acos(-1.0)*k/n);
        total += sum(n, maxM, 0, 0, 0, 0, 0, 1);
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
