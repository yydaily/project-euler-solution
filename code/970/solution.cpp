#include <iostream>
#include <string>
#include <cmath>
using I = long long;

// Each constant is rounded to 24 places and split at 12. See constants.py.
double difference(I n, I a, I b, I m, I c, I d) {
    return (n*a-m*c)*1e-12 + (n*b-m*d)*1e-24;
}

std::string solve() {
    I n = 1000000;
    double x = -2.088843015613044, y = 7.461489285654254;
    I k = (I)(-n*x/std::log(10.0))-1;
    I m = (I)std::round(n*y/(2*std::acos(-1.0)));
    double real = difference(k, 2302585092994LL, 45684017991LL,
                             n, 2088843015613LL, 43855957087LL);
    double phase = difference(n, 7461489285654LL, 254556906117LL,
                              m, 6283185307179LL, 586476925287LL);
    double f = 2.0/3 + 2*std::exp(real)*(x*std::cos(phase)+y*std::sin(phase))/(x*x+y*y);
    std::string answer;
    while (answer.size() < 8) {
        f *= 10;
        int digit = (int)f;
        f -= digit;
        if (digit != 6) answer += char('0'+digit);
    }
    return answer;
}

int main() {
    std::cout << solve() << '\n';
}
