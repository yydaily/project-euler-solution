#include <cmath>
#include <iomanip>
#include <iostream>
#include <sstream>

double squares(double n) {
    return n*(n+1)*(2*n+1)/6;
}

double solve(long long limit) {
    double n = limit, m = (limit+1)/2;
    double h = 0;
    if (limit < 10000) {
        for (long long k = (limit+1)/2+1; k <= limit; k++) h += 1.0/k;
    } else {
        // Difference H(n)-H(m), with error O(m^-4).
        h = std::log(n/m)+(1/n-1/m)/2+(1/(m*m)-1/(n*n))/12;
    }
    double linear = (n-m)*(n+m+1)/2;
    return (squares(m)-m)/6 + 5*(squares(n)-squares(m))/6
         - (2*n+1)*linear + (9*n*(n+1)+1)*(n-m)/6 - squares(n)*h;
}

int main() {
    std::ostringstream s;
    s << std::scientific << std::setprecision(9) << solve(100000000000LL);
    auto text = s.str();
    text.erase(text.find('+'), 1);
    std::cout << text << '\n';
}
