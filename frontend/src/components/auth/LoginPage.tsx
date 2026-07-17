import { FormEvent, useMemo, useState } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import {
  Alert,
  Box,
  Button,
  CircularProgress,
  Container,
  Paper,
  Stack,
  TextField,
  Typography,
} from '@mui/material';
import LoginOutlinedIcon from '@mui/icons-material/LoginOutlined';
import ShieldOutlinedIcon from '@mui/icons-material/ShieldOutlined';
import { useMutation } from '@tanstack/react-query';
import { ZodError } from 'zod';
import { authService } from '../../services/authService';
import { loginSchema, otpSchema } from '../../types/auth.types';
import { useAuth } from '../../hooks/useAuth';
import { decodeTokenClaims } from '../../utils/tokenManager';

type Step = 'credentials' | 'otp';

export function LoginPage() {
  const { role } = useParams<{ role?: string }>();
  const navigate = useNavigate();
  const { completeLogin } = useAuth();
  const [step, setStep] = useState<Step>('credentials');
  const defaultEmail = role === 'customer' ? 'customer@test.com' : 
                       role === 'underwriter' ? 'underwriter@test.com' : 
                       'admin@test.com';
                       
  const defaultPassword = 'admin123'; // All test users share the admin123 password hash

  const [email, setEmail] = useState(defaultEmail);
  const [password, setPassword] = useState(defaultPassword);
  const [otp, setOtp] = useState('');
  const [demoOTP, setDemoOTP] = useState<string | undefined>(undefined);
  const [fieldError, setFieldError] = useState<string | null>(null);

  const loginMutation = useMutation({
    mutationFn: () => authService.login(email, password),
    onSuccess: (data) => {
      setFieldError(null);
      setDemoOTP(data.demo_otp);
      setStep('otp');
    },
  });

  const otpMutation = useMutation({
    mutationFn: () => authService.verifyOTP(email, otp),
    onSuccess: (tokens) => {
      completeLogin(tokens);
      // Decode role from the JWT to determine the right portal
      try {
        const user = decodeTokenClaims(tokens.access_token);
        const userRole = user?.role || 'admin';
        
        if (userRole === 'underwriter') {
          navigate('/underwriter/dashboard', { replace: true });
        } else if (userRole === 'customer' || userRole === 'farmer') {
          navigate('/customer/dashboard', { replace: true });
        } else {
          navigate('/dashboard', { replace: true });
        }
      } catch {
        navigate('/dashboard', { replace: true });
      }
    },
  });

  const serverError = useMemo(() => {
    const error = loginMutation.error ?? otpMutation.error;
    if (!error) {
      return null;
    }
    return 'Request failed. Check the backend service and entered values.';
  }, [loginMutation.error, otpMutation.error]);

  function handleLoginSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    try {
      loginSchema.parse({ email, password });
      setFieldError(null);
      loginMutation.mutate();
    } catch (error) {
      setFieldError(error instanceof ZodError ? error.errors[0]?.message ?? 'Invalid form' : 'Invalid form');
    }
  }

  function handleOTPSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    try {
      otpSchema.parse({ otp });
      setFieldError(null);
      otpMutation.mutate();
    } catch (error) {
      setFieldError(error instanceof ZodError ? error.errors[0]?.message ?? 'Invalid OTP' : 'Invalid OTP');
    }
  }

  const isLoading = loginMutation.isPending || otpMutation.isPending;

  return (
    <Box className="auth-page">
      <Container maxWidth="sm">
        <Paper elevation={0} className="auth-panel">
          <Stack spacing={3}>
            <Box>
              <Typography variant="h4" component="h1">
                AgroNexus {role ? role.charAt(0).toUpperCase() + role.slice(1) + ' Portal' : ''}
              </Typography>
              <Typography color="text.secondary" sx={{ mt: 1 }}>
                Agricultural insurance GIS reporting
              </Typography>
            </Box>

            {(fieldError || serverError) && <Alert severity="error">{fieldError ?? serverError}</Alert>}

            {step === 'credentials' ? (
              <Box component="form" onSubmit={handleLoginSubmit}>
                <Stack spacing={2.5}>
                  <TextField
                    autoComplete="email"
                    label="Email"
                    value={email}
                    onChange={(event) => setEmail(event.target.value)}
                    fullWidth
                  />
                  <TextField
                    autoComplete="current-password"
                    label="Password"
                    type="password"
                    value={password}
                    onChange={(event) => setPassword(event.target.value)}
                    fullWidth
                  />
                  <Button
                    disabled={isLoading}
                    endIcon={isLoading ? <CircularProgress color="inherit" size={18} /> : <LoginOutlinedIcon />}
                    size="large"
                    type="submit"
                    variant="contained"
                  >
                    Continue
                  </Button>
                </Stack>
              </Box>
            ) : (
              <Box component="form" onSubmit={handleOTPSubmit}>
                <Stack spacing={2.5}>
                  {demoOTP ? (
                    <Alert severity="warning" sx={{ border: '2px dashed #f57c00' }}>
                      <Typography variant="subtitle2" fontWeight="bold">Demo Mode</Typography>
                      <Typography variant="h4" sx={{ letterSpacing: 8, fontFamily: 'monospace', fontWeight: 700, my: 1 }}>
                        {demoOTP}
                      </Typography>
                      <Typography variant="caption">Temporary demo feature — Not for production</Typography>
                    </Alert>
                  ) : (
                    <Alert severity="info">Use the OTP printed by the auth service console.</Alert>
                  )}
                  <TextField
                    autoComplete="one-time-code"
                    inputProps={{ inputMode: 'numeric', maxLength: 6 }}
                    label="OTP"
                    value={otp}
                    onChange={(event) => setOtp(event.target.value.replace(/\D/g, '').slice(0, 6))}
                    fullWidth
                  />
                  <Stack direction="row" spacing={1.5}>
                    <Button disabled={isLoading} onClick={() => setStep('credentials')} variant="outlined">
                      Back
                    </Button>
                    <Button
                      disabled={isLoading}
                      endIcon={isLoading ? <CircularProgress color="inherit" size={18} /> : <ShieldOutlinedIcon />}
                      size="large"
                      type="submit"
                      variant="contained"
                    >
                      Verify
                    </Button>
                  </Stack>
                </Stack>
              </Box>
            )}
          </Stack>
        </Paper>
      </Container>
    </Box>
  );
}
