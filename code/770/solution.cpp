#include <iostream>
#include <vector>
#include <iomanip>
#include <stdexcept>

long long threshold(long long a, long long b) {
    // a/b = X/(2-X). Enclose pi between consecutive billionths.
    long long scaled = a*a*1000000000;
    long long low = b*b*3141592653LL;
    long long high = b*b*3141592654LL;
    long long n = (4*scaled + 3*low - 1) / (4*low);
    if ((3*n-2)*high >= 3*scaled)
        throw std::logic_error("Bounds do not certify the previous integer");
    return n;
}

int main() {
    std::cout << threshold(19999, 1) << '\n';
}
